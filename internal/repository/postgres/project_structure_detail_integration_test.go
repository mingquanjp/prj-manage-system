//go:build integration

package postgres_test

import (
	"reflect"
	"testing"

	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
)

func TestProjectStructureDetailRequirementsShareSnapshot(t *testing.T) {
	f, _, lead, project, group := structureFixture(t)
	s := structureService(t, f.DB.Conn)
	skill := structureSkill(t, f, "Detail snapshot")
	before, err := s.CreateTask(t.Context(), structureInput(lead.UserID, project, group, skill))
	authdb.Require(t, "tạo đặc tả nền", err)
	writer := structureService(t, f.DB.Connect(t))
	patch := structureUpdate(lead.UserID, before)
	patch.Changes.Description = "Đầu ra mới"
	patch.Changes.Requirements[0].Weight = 5
	changed := false
	// Hook chạy sau header và trước truy vấn requirements để phát hiện dữ liệu bị trộn giữa hai phiên bản.
	reader := structureService(t, catalogHookDB{db: f.DB.Conn, hook: func() {
		_, err := writer.UpdateTask(t.Context(), patch)
		authdb.Require(t, "sửa task qua adapter trong khi GET đang đọc", err)
		changed = true
	}})
	snapshot, err := reader.Task(t.Context(), st.Query{ActorID: lead.UserID, ID: before.ID})
	authdb.Require(t, "chi tiết trong snapshot cũ", err)
	if !changed || !reflect.DeepEqual(snapshot, before) {
		t.Fatal("header và requirements phải thuộc cùng snapshot")
	}
	after, err := s.Task(t.Context(), st.Query{ActorID: lead.UserID, ID: before.ID})
	authdb.Require(t, "GET mới sau commit", err)
	if after.Description != "Đầu ra mới" || len(after.Requirements) != 1 || after.Requirements[0].Weight != 5 || after.Requirements[0].ID != before.Requirements[0].ID {
		t.Fatal("GET mới phải thấy đầy đủ đặc tả đã commit, giữ ID requirement")
	}
}
