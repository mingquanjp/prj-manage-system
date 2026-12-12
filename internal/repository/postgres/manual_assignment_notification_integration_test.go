//go:build integration

package postgres_test

import (
	"errors"
	"strings"
	"sync"
	"testing"

	n "ai-staffing/internal/service/notification"
	"ai-staffing/internal/testutil/authdb"
)

func TestMASNotificationMixedReadAndSnapshot(t *testing.T) {
	f := authdb.NewFixture(t)
	owner := f.AddAccount(t, authdb.AccountOptions{Email: "recipient@example.invalid"})
	other := f.AddAccount(t, authdb.AccountOptions{Email: "other@example.invalid", Roles: []string{"ADMIN", "DIRECTOR"}})
	// Fixture này chỉ kiểm bên đọc; transaction phân công được kiểm bằng adapter Confirm riêng.
	for _, pair := range [][2]string{{"PROFILE_CHANGE_APPROVED", "PROFILE_CHANGE_REQUEST"}, {"SKILL_CHANGE_REJECTED", "SKILL_CHANGE_REQUEST"}, {"TASK_ASSIGNED", "TASK"}} {
		pcExec(t, f, `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,$2,$3,7,'Có cập nhật công việc.')`, owner.UserID, pair[0], pair[1])
	}
	service := notificationService(t, f.DB.Conn)
	page, err := service.List(t.Context(), n.ListQuery{ActorID: owner.UserID, PageSize: 100})
	authdb.Require(t, "đọc ba miền", err)
	if page.Total != 3 || page.UnreadCount != 3 || len(page.Items) != 3 {
		t.Fatal("mixed count/items sai")
	}
	var taskID int
	for _, item := range page.Items {
		if item.Type == "TASK_ASSIGNED" {
			taskID = item.ID
			if item.ResourceType != "TASK" {
				t.Fatal("sai resource")
			}
		}
	}
	if taskID == 0 {
		t.Fatal("thiếu TASK_ASSIGNED")
	}
	outside := notificationList(t, service, other, "all", 1)
	if outside.Total != 0 || len(outside.Items) != 0 {
		t.Fatal("role hệ thống mở notification người khác")
	}
	if err = service.MarkRead(t.Context(), n.ReadCommand{ActorID: other.UserID, NotificationID: taskID}); !errors.Is(err, n.ErrNotFound) {
		t.Fatal("own-read ngoài quyền")
	}
	// Người nhận không có trách nhiệm dự án vẫn được read thông báo của mình.
	authdb.Require(t, "own read", service.MarkRead(t.Context(), n.ReadCommand{ActorID: owner.UserID, NotificationID: taskID}))
	var first string
	authdb.Require(t, "read timestamp", f.DB.Conn.QueryRow(t.Context(), `SELECT read_at::text FROM notifications WHERE notification_id=$1`, taskID).Scan(&first))
	authdb.Require(t, "read lặp", service.MarkRead(t.Context(), n.ReadCommand{ActorID: owner.UserID, NotificationID: taskID}))
	var again string
	authdb.Require(t, "read timestamp lặp", f.DB.Conn.QueryRow(t.Context(), `SELECT read_at::text FROM notifications WHERE notification_id=$1`, taskID).Scan(&again))
	if first != again {
		t.Fatal("read lặp đổi thời điểm")
	}
	unread := notificationList(t, service, owner, "unread", 1)
	if unread.Total != 2 || unread.UnreadCount != 2 || len(unread.Items) != 1 {
		t.Fatal("filter mixed sai")
	}
	empty := notificationList(t, service, owner, "all", 2147483647)
	if empty.Total != 3 || empty.UnreadCount != 2 || len(empty.Items) != 0 {
		t.Fatal("page rỗng mất count")
	}
	var once sync.Once
	reader := notificationService(t, catalogHookDB{db: f.DB.Connect(t), afterRow: func(sql string) {
		if strings.Contains(sql, "count(*) FILTER") {
			once.Do(func() {
				pcExec(t, f, `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,'TASK_ASSIGNED','TASK',8,'Bạn được giao công việc mới.')`, owner.UserID)
			})
		}
	}})
	snapshot, err := reader.List(t.Context(), n.ListQuery{ActorID: owner.UserID, PageSize: 100})
	authdb.Require(t, "snapshot mixed", err)
	if snapshot.Total != 3 || snapshot.UnreadCount != 2 || len(snapshot.Items) != 3 {
		t.Fatal("count/items khác snapshot")
	}
	current, err := service.List(t.Context(), n.ListQuery{ActorID: owner.UserID, PageSize: 100})
	authdb.Require(t, "snapshot sau", err)
	if current.Total != 4 || current.UnreadCount != 3 {
		t.Fatal("writer xen snapshot không lưu")
	}
}

func TestMASNotificationTaskReadFaults(t *testing.T) {
	for _, mode := range []string{"rollback", "lost"} {
		t.Run(mode, func(t *testing.T) {
			f := authdb.NewFixture(t)
			owner := f.AddAccount(t, authdb.AccountOptions{Email: "owner@example.invalid"})
			var id int
			authdb.Require(t, "fixture task notification", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,'TASK_ASSIGNED','TASK',7,'Bạn được giao công việc mới.') RETURNING notification_id`, owner.UserID).Scan(&id))
			var db accountBeginner = accountCommitRollbackDB{f.DB.Conn}
			want := n.ErrPersistence
			if mode == "lost" {
				db = catalogHookDB{db: f.DB.Conn, commitLost: true}
				want = n.ErrCommitUnknown
			}
			if err := notificationService(t, db).MarkRead(t.Context(), n.ReadCommand{ActorID: owner.UserID, NotificationID: id}); !errors.Is(err, want) {
				t.Fatal("sai phân loại commit read")
			}
			p, err := notificationService(t, f.DB.Conn).List(t.Context(), n.ListQuery{ActorID: owner.UserID})
			authdb.Require(t, "đối soát read", err)
			if len(p.Items) != 1 || (p.Items[0].ReadAt != nil) != (mode == "lost") {
				t.Fatal("kết quả read không khớp DB")
			}
		})
	}
}
