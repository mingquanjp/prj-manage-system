//go:build integration

package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
)

func TestTaskCodesConcurrentCreateAndPreservation(t *testing.T) {
	f, _, lead, project, group := structureFixture(t)
	skill := structureSkill(t, f, "Kỹ năng cấp mã")
	input := structureInput(lead.UserID, project, group, skill)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	first, second := f.DB.Connect(t), f.DB.Connect(t)
	block, release, entered := catalogBarrier(t, ctx)
	results := make(chan st.TaskDetail, 2)
	errors := make(chan error, 2)
	create := func(s *st.Service) { v, e := s.CreateTask(ctx, input); results <- v; errors <- e }
	go create(structureService(t, catalogHookDB{db: first, beforeCommit: block}))
	waitCatalogSignal(t, ctx, entered)
	go create(structureService(t, second))
	observer, e := f.DB.Conn.Begin(ctx)
	authdb.Require(t, "observer cấp mã", e)
	defer observer.Rollback(context.Background())
	waitForAuthLock(t, ctx, observer, first.PgConn().PID(), second.PgConn().PID())
	release()
	for range 2 {
		authdb.Require(t, "hai create adapter thật", <-errors)
	}
	a, b := <-results, <-results
	if a.ID == b.ID || a.Code == b.Code || !((a.Code == "P01-1" && b.Code == "P01-2") || (a.Code == "P01-2" && b.Code == "P01-1")) {
		t.Fatal("cấp mã đồng thời trùng hoặc sai thứ tự")
	}
	// Xóa chỉ trên DB case để kiểm bộ cấp mã; sản phẩm không cung cấp thao tác xóa task.
	_, e = f.DB.Conn.Exec(ctx, `DELETE FROM task_status_history WHERE task_id=$1`, a.ID)
	authdb.Require(t, "dọn lịch sử task case", e)
	_, e = f.DB.Conn.Exec(ctx, `DELETE FROM task_requirements WHERE task_id=$1`, a.ID)
	authdb.Require(t, "dọn requirements task case", e)
	_, e = f.DB.Conn.Exec(ctx, `DELETE FROM tasks WHERE task_id=$1`, a.ID)
	authdb.Require(t, "xóa task trên DB case", e)
	s := structureService(t, f.DB.Conn)
	c, e := s.CreateTask(ctx, input)
	authdb.Require(t, "cấp sau xóa", e)
	if c.Code != "P01-3" {
		t.Fatal("tái sử dụng mã đã xóa")
	}
	_, e = f.DB.Conn.Exec(ctx, `UPDATE tasks SET task_code='LEGACY-CODE' WHERE task_id=$1`, c.ID)
	authdb.Require(t, "fixture mã cũ", e)
	c, e = s.Task(ctx, st.Query{ActorID: lead.UserID, ID: c.ID})
	authdb.Require(t, "đọc mã cũ", e)
	patch := structureUpdate(lead.UserID, c)
	patch.Changes.Name = "Đổi tên giữ mã"
	edited, e := s.UpdateTask(ctx, patch)
	authdb.Require(t, "sửa task mã cũ", e)
	if edited.Code != "LEGACY-CODE" || edited.ID != c.ID {
		t.Fatal("sửa đặc tả làm đổi định danh")
	}
	_, e = f.DB.Conn.Exec(ctx, `UPDATE projects SET project_code=$1,next_task_number=2147483647 WHERE project_id=$2`, strings.Repeat("D", 30), project)
	authdb.Require(t, "mã dự án dài tối đa", e)
	last, e := s.CreateTask(ctx, input)
	authdb.Require(t, "cấp số cuối", e)
	if last.Code != strings.Repeat("D", 30)+"-2147483647" {
		t.Fatal("cắt mã dự án hoặc số cuối")
	}
	_, e = s.CreateTask(ctx, input)
	if e == nil {
		t.Fatal("vượt miền cấp mã vẫn ghi")
	}
}
