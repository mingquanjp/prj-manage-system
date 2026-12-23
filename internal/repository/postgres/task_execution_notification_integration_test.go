//go:build integration

package postgres_test

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	n "ai-staffing/internal/service/notification"
	"ai-staffing/internal/testutil/authdb"
)

// Fixture chỉ kiểm đọc thông báo trộn; chuỗi ghi TEX được kiểm bằng adapter nghiệp vụ riêng.
func texNotificationFixture(t *testing.T, f *authdb.Fixture, recipient int, event, resource string) int {
	t.Helper()
	var id int
	authdb.Require(t, "thông báo tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,$2,$3,701,'Có kết quả công việc.') RETURNING notification_id`, recipient, event, resource).Scan(&id))
	return id
}

func TestTaskExecutionNotificationMixedOwnRead(t *testing.T) {
	f := authdb.NewFixture(t)
	owner := f.AddAccount(t, authdb.AccountOptions{Email: "owner@example.invalid", Roles: []string{"DIRECTOR", "HR", "ADMIN"}})
	other := f.AddAccount(t, authdb.AccountOptions{Email: "other@example.invalid"})
	for _, pair := range []struct{ event, resource string }{
		{"PROFILE_CHANGE_APPROVED", "PROFILE_CHANGE_REQUEST"},
		{"SKILL_CHANGE_REJECTED", "SKILL_CHANGE_REQUEST"},
		{"TASK_ASSIGNED", "TASK"},
		{"TASK_SUBMITTED", "TASK_SUBMISSION"},
		{"TASK_CHANGES_REQUESTED", "TASK_SUBMISSION"},
		{"TASK_ACCEPTED", "TASK_SUBMISSION"},
	} {
		texNotificationFixture(t, f, owner.UserID, pair.event, pair.resource)
	}
	s := notificationService(t, f.DB.Conn)
	p, err := s.List(t.Context(), n.ListQuery{ActorID: owner.UserID, PageSize: 20})
	authdb.Require(t, "đọc trộn", err)
	if p.Total != 6 || p.UnreadCount != 6 || len(p.Items) != 6 {
		t.Fatal("count hoặc các loại thông báo sai")
	}
	id := p.Items[0].ID
	if err = s.MarkRead(t.Context(), n.ReadCommand{ActorID: other.UserID, NotificationID: id}); !errors.Is(err, n.ErrNotFound) {
		t.Fatal("read ngoài quyền")
	}
	// Own-read không phụ thuộc quyền mở submission, kể cả khi các role đã bị thu hồi.
	pcExec(t, f, `DELETE FROM user_roles WHERE user_id=$1`, owner.UserID)
	authdb.Require(t, "own-read", s.MarkRead(t.Context(), n.ReadCommand{ActorID: owner.UserID, NotificationID: id}))
	var before, after time.Time
	authdb.Require(t, "read lần đầu", f.DB.Conn.QueryRow(t.Context(), `SELECT read_at FROM notifications WHERE notification_id=$1`, id).Scan(&before))
	authdb.Require(t, "read lặp", s.MarkRead(t.Context(), n.ReadCommand{ActorID: owner.UserID, NotificationID: id}))
	authdb.Require(t, "read không đổi", f.DB.Conn.QueryRow(t.Context(), `SELECT read_at FROM notifications WHERE notification_id=$1`, id).Scan(&after))
	if !before.Equal(after) {
		t.Fatal("read lặp thay thời điểm")
	}
	unread := notificationList(t, s, owner, "unread", 1)
	if unread.Total != 5 || unread.UnreadCount != 5 || len(unread.Items) != 1 {
		t.Fatal("filter/count sai")
	}
	empty := notificationList(t, s, owner, "all", 2147483647)
	if empty.Total != 6 || empty.UnreadCount != 5 || len(empty.Items) != 0 {
		t.Fatal("trang rỗng mất count")
	}
}

func TestTaskExecutionNotificationMixedSnapshot(t *testing.T) {
	for _, mode := range []string{"insert", "read"} {
		t.Run(mode, func(t *testing.T) {
			f := authdb.NewFixture(t)
			owner := f.AddAccount(t, authdb.AccountOptions{Email: "owner@example.invalid"})
			texNotificationFixture(t, f, owner.UserID, "PROFILE_CHANGE_APPROVED", "PROFILE_CHANGE_REQUEST")
			texNotificationFixture(t, f, owner.UserID, "SKILL_CHANGE_APPROVED", "SKILL_CHANGE_REQUEST")
			texNotificationFixture(t, f, owner.UserID, "TASK_ASSIGNED", "TASK")
			id := texNotificationFixture(t, f, owner.UserID, "TASK_SUBMITTED", "TASK_SUBMISSION")
			writer := notificationService(t, f.DB.Connect(t))
			var once sync.Once
			// Connection khác commit giữa count và items để kiểm REPEATABLE READ.
			reader := notificationService(t, catalogHookDB{db: f.DB.Connect(t), afterRow: func(sql string) {
				if strings.Contains(sql, "count(*) FILTER") {
					once.Do(func() {
						if mode == "insert" {
							texNotificationFixture(t, f, owner.UserID, "TASK_ACCEPTED", "TASK_SUBMISSION")
						} else {
							authdb.Require(t, "read xen giữa", writer.MarkRead(t.Context(), n.ReadCommand{ActorID: owner.UserID, NotificationID: id}))
						}
					})
				}
			}})
			p, err := reader.List(t.Context(), n.ListQuery{ActorID: owner.UserID, Filter: "unread", PageSize: 20})
			authdb.Require(t, "snapshot", err)
			if p.Total != 4 || p.UnreadCount != 4 || len(p.Items) != 4 {
				t.Fatal("count/items khác snapshot")
			}
			for _, item := range p.Items {
				if item.ReadAt != nil {
					t.Fatal("read mới lọt snapshot")
				}
			}
			after := notificationList(t, writer, owner, "unread", 1)
			want := int64(5)
			if mode == "read" {
				want = 3
			}
			if after.Total != want || after.UnreadCount != want {
				t.Fatal("mutation chưa commit")
			}
		})
	}
}

func TestTaskExecutionNotificationInvalidPersistedPairs(t *testing.T) {
	for _, pair := range []struct{ event, resource string }{
		{"TASK_SUBMITTED", "TASK"}, {"TASK_CHANGES_REQUESTED", "PROFILE_CHANGE_REQUEST"}, {"TASK_ACCEPTED", "SKILL_CHANGE_REQUEST"}, {"TASK_ASSIGNED", "TASK_SUBMISSION"},
	} {
		t.Run(pair.event, func(t *testing.T) {
			f := authdb.NewFixture(t)
			owner := f.AddAccount(t, authdb.AccountOptions{Email: "owner@example.invalid"})
			texNotificationFixture(t, f, owner.UserID, pair.event, pair.resource)
			p, err := notificationService(t, f.DB.Conn).List(t.Context(), n.ListQuery{ActorID: owner.UserID})
			if !errors.Is(err, n.ErrPersistence) || len(p.Items) != 0 {
				t.Fatal("projection sai cặp không được phát ra")
			}
		})
	}
}
