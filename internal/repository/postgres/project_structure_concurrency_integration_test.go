//go:build integration

package postgres_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	sc "ai-staffing/internal/service/skillcatalog"
	"ai-staffing/internal/testutil/authdb"
)

func TestProjectStructureRaceActualCatalogDelete(t *testing.T) {
	for _, update := range []bool{false, true} {
		for _, taskFirst := range []bool{false, true} {
			name := "create/delete"
			if update {
				name = "update/delete"
			}
			if taskFirst {
				name += " task-first"
			} else {
				name += " delete-first"
			}
			t.Run(name, func(t *testing.T) {
				f, _, lead, project, group := structureFixture(t)
				ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
				defer cancel()
				director := f.AddAccount(t, authdb.AccountOptions{Email: "catalog-race@example.invalid", Roles: []string{"DIRECTOR"}})
				catalog := skillCatalogService(t, f.DB.Conn)
				category := skillCatalogCreate(t, catalog, director.UserID, sc.Categories, "Category race", 0)
				skill := skillCatalogCreate(t, catalog, director.UserID, sc.Skills, "Skill race", category.ID)
				cmd := structureInput(lead.UserID, project, group, skill.ID)
				if update {
					oldSkill := structureSkill(t, f, "Old skill")
					d, e := structureService(t, f.DB.Conn).CreateTask(ctx, structureInput(lead.UserID, project, group, oldSkill))
					authdb.Require(t, "task trước update", e)
					cmd = structureUpdate(lead.UserID, d)
					cmd.Changes.Requirements = append(cmd.Changes.Requirements, st.RequirementValue{SkillID: skill.ID, Level: "BASIC", Weight: 1})
				}
				firstConn, secondConn := f.DB.Connect(t), f.DB.Connect(t)
				block, release, entered := catalogBarrier(t, ctx)
				var taskDB, deleteDB accountBeginner = firstConn, secondConn
				if taskFirst {
					taskDB = catalogHookDB{db: firstConn, beforeCommit: block}
				} else {
					deleteDB = catalogHookDB{db: secondConn, beforeCommit: block}
				}
				taskService := structureService(t, taskDB)
				deleteService := skillCatalogService(t, deleteDB)
				taskDone, deleteDone := make(chan error, 1), make(chan error, 1)
				write := func() {
					var e error
					if update {
						_, e = taskService.UpdateTask(ctx, cmd)
					} else {
						_, e = taskService.CreateTask(ctx, cmd)
					}
					taskDone <- e
				}
				remove := func() {
					deleteDone <- deleteService.Delete(ctx, sc.Command{ActorID: director.UserID, Kind: sc.Skills, ID: skill.ID, ExpectedBefore: sc.Before{Name: skill.Name, CategoryID: category.ID}})
				}
				holder, waiter := firstConn.PgConn().PID(), secondConn.PgConn().PID()
				if taskFirst {
					go write()
				} else {
					holder, waiter = waiter, holder
					go remove()
				}
				waitCatalogSignal(t, ctx, entered)
				observer, e := f.DB.Conn.Begin(ctx)
				authdb.Require(t, "observer hai adapter thật", e)
				defer observer.Rollback(context.Background())
				if taskFirst {
					go remove()
				} else {
					go write()
				}
				waitForAuthLock(t, ctx, observer, holder, waiter)
				release()
				written, deleted := catalogResult(t, ctx, taskDone), catalogResult(t, ctx, deleteDone)
				authdb.Require(t, "đóng observer", observer.Rollback(ctx))
				if taskFirst {
					authdb.Require(t, "task thắng", written)
					structureError(t, deleted, sc.ErrCatalogInUse)
					if catalogCount(t, f, `SELECT count(*) FROM task_requirements WHERE skill_id=$1`, skill.ID) != 1 {
						t.Fatal("thiếu requirement sau write")
					}
				} else {
					authdb.Require(t, "delete thắng", deleted)
					structureError(t, written, ps.ErrReferenceConflict)
					if catalogCount(t, f, `SELECT count(*) FROM task_requirements WHERE skill_id=$1`, skill.ID) != 0 {
						t.Fatal("mất atomicity khi catalog bị xóa")
					}
				}
			})
		}
	}
}
func TestProjectStructureConcurrentStale(t *testing.T) {
	f, _, lead, project, group := structureFixture(t)
	skill := structureSkill(t, f, "Stale skill")
	d, e := structureService(t, f.DB.Conn).CreateTask(t.Context(), structureInput(lead.UserID, project, group, skill))
	authdb.Require(t, "task gốc", e)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	first, second := f.DB.Connect(t), f.DB.Connect(t)
	block, release, entered := catalogBarrier(t, ctx)
	a, b := structureUpdate(lead.UserID, d), structureUpdate(lead.UserID, d)
	a.Changes.Name = "First"
	b.Changes.Name = "Second"
	done1, done2 := make(chan error, 1), make(chan error, 1)
	go func() {
		_, e := structureService(t, catalogHookDB{db: first, beforeCommit: block}).UpdateTask(ctx, a)
		done1 <- e
	}()
	waitCatalogSignal(t, ctx, entered)
	observer, e := f.DB.Conn.Begin(ctx)
	authdb.Require(t, "observer stale", e)
	defer observer.Rollback(context.Background())
	go func() { _, e := structureService(t, second).UpdateTask(ctx, b); done2 <- e }()
	waitForAuthLock(t, ctx, observer, first.PgConn().PID(), second.PgConn().PID())
	release()
	authdb.Require(t, "writer đầu", catalogResult(t, ctx, done1))
	structureError(t, catalogResult(t, ctx, done2), ps.ErrStale)
	authdb.Require(t, "đóng observer stale", observer.Rollback(ctx))
	fresh, e := structureService(t, f.DB.Conn).Task(ctx, st.Query{ActorID: lead.UserID, ID: d.ID})
	authdb.Require(t, "đối soát stale", e)
	if fresh.Name != "First" || catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE operation='TASK_SPEC_UPDATED'`) != 1 {
		t.Fatal("stale ghi đè hoặc nhân audit")
	}
}
func TestProjectStructureRechecksLeadAndTimeout(t *testing.T) {
	for _, mode := range []string{"lead changed", "timeout", "limited"} {
		t.Run(mode, func(t *testing.T) {
			f, pm, lead, project, _ := structureFixture(t)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			holder, worker := f.DB.Connect(t), f.DB.Connect(t)
			tx, e := holder.Begin(ctx)
			authdb.Require(t, "khóa đối ứng", e)
			defer tx.Rollback(context.Background())
			var id int
			if mode == "limited" {
				authdb.Require(t, "khóa user actor", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, lead.UserID).Scan(&id))
			} else {
				authdb.Require(t, "khóa dự án", tx.QueryRow(ctx, `SELECT project_id FROM projects WHERE project_id=$1 FOR UPDATE`, project).Scan(&id))
			}
			timeout := 10 * time.Second
			if mode == "timeout" {
				timeout = 300 * time.Millisecond
			}
			repo, e := postgres.NewProjectStructureRepository(worker, timeout)
			authdb.Require(t, "adapter timeout", e)
			s := st.NewService(repo)
			done := make(chan error, 1)
			go func() {
				_, e := s.CreateGroup(ctx, st.GroupCommand{ActorID: lead.UserID, ProjectID: project, Changes: st.GroupValues{Name: "Không được lưu"}})
				done <- e
			}()
			waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
			if mode == "timeout" {
				structureError(t, catalogResult(t, ctx, done), ps.ErrUnavailable)
			} else {
				// Writer fixture chỉ đổi quyền dưới khóa để kiểm recheck, không chứng minh adapter appoint.
				if mode == "limited" {
					_, e = tx.Exec(ctx, `UPDATE users SET must_change_password=true WHERE user_id=$1`, lead.UserID)
				} else {
					_, e = tx.Exec(ctx, `UPDATE projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, pm.EmployeeID, project)
				}
				authdb.Require(t, "đổi quyền dưới khóa", e)
				authdb.Require(t, "commit đổi quyền", tx.Commit(ctx))
				want := ps.ErrNotFound
				if mode == "limited" {
					want = ps.ErrPasswordChangeRequired
				}
				structureError(t, catalogResult(t, ctx, done), want)
			}
			if catalogCount(t, f, `SELECT count(*) FROM task_groups WHERE group_name='Không được lưu'`) != 0 {
				t.Fatal("mất quyền hoặc timeout vẫn lưu")
			}
		})
	}
}
func TestProjectStructureReadSnapshot(t *testing.T) {
	f, pm, lead, project, group := structureFixture(t)
	skill := structureSkill(t, f, "Snapshot skill")
	s := structureService(t, f.DB.Conn)
	cmd := structureInput(lead.UserID, project, group, skill)
	_, e := s.CreateTask(t.Context(), cmd)
	authdb.Require(t, "task trước snapshot", e)
	writer := f.DB.Connect(t)
	hook := func() {
		cmd.Changes.Code = "T02"
		_, e := structureService(t, writer).CreateTask(t.Context(), cmd)
		authdb.Require(t, "writer sau count", e)
		_, e = writer.Exec(t.Context(), `UPDATE projects SET pm_employee_id=$1 WHERE project_id=$2`, lead.EmployeeID, project)
		authdb.Require(t, "đổi trách nhiệm sau actor snapshot", e)
	}
	page, e := structureService(t, catalogHookDB{db: f.DB.Conn, hook: hook}).Tasks(t.Context(), st.Query{ActorID: pm.UserID, ProjectID: project})
	authdb.Require(t, "đọc snapshot", e)
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatal("count/items khác snapshot")
	}
	_, e = s.Tasks(t.Context(), st.Query{ActorID: pm.UserID, ProjectID: project})
	structureError(t, e, ps.ErrNotFound)
}

func TestProjectStructureCategoryMoveAfterReferenceSnapshot(t *testing.T) {
	for _, update := range []bool{false, true} {
		name := "create"
		if update {
			name = "update"
		}
		t.Run(name, func(t *testing.T) {
			f, _, lead, project, group := structureFixture(t)
			ctx := t.Context()
			director := f.AddAccount(t, authdb.AccountOptions{Email: "category-move@example.invalid", Roles: []string{"DIRECTOR"}})
			catalog := skillCatalogService(t, f.DB.Conn)
			oldCategory := skillCatalogCreate(t, catalog, director.UserID, sc.Categories, "Old category", 0)
			newCategory := skillCatalogCreate(t, catalog, director.UserID, sc.Categories, "New category", 0)
			skill := skillCatalogCreate(t, catalog, director.UserID, sc.Skills, "Moving skill", oldCategory.ID)
			cmd := structureInput(lead.UserID, project, group, skill.ID)
			var before st.TaskDetail
			if update {
				oldSkill := structureSkill(t, f, "Stable skill")
				d, e := structureService(t, f.DB.Conn).CreateTask(ctx, structureInput(lead.UserID, project, group, oldSkill))
				authdb.Require(t, "task trước catalog move", e)
				before = d
				cmd = structureUpdate(lead.UserID, d)
				cmd.Changes.Requirements = append(cmd.Changes.Requirements, st.RequirementValue{SkillID: skill.ID, Level: "BASIC", Weight: 1})
				// Moving skill có ID nhỏ hơn stable skill nên là snapshot đầu trong tập đã sort.
			}
			writer := f.DB.Connect(t)
			count := 0
			moved := false
			hook := func(sql string) {
				if sql != `SELECT category_id FROM public.skills WHERE skill_id=$1` {
					return
				}
				count++
				if count != 1 {
					return
				}
				_, e := skillCatalogService(t, writer).Update(ctx, sc.Command{ActorID: director.UserID, Kind: sc.Skills, ID: skill.ID, Name: skill.Name, CategoryID: newCategory.ID, ExpectedBefore: sc.Before{Name: skill.Name, CategoryID: oldCategory.ID}})
				authdb.Require(t, "catalog adapter đổi nhóm sau snapshot", e)
				moved = true
			}
			s := structureService(t, catalogHookDB{db: f.DB.Conn, afterRow: hook})
			var e error
			if update {
				_, e = s.UpdateTask(ctx, cmd)
			} else {
				_, e = s.CreateTask(ctx, cmd)
			}
			structureError(t, e, ps.ErrReferenceConflict)
			if !moved {
				t.Fatal("không chạm barrier snapshot category")
			}
			if update {
				after, e := structureService(t, f.DB.Conn).Task(ctx, st.Query{ActorID: lead.UserID, ID: before.ID})
				authdb.Require(t, "đối soát update", e)
				if !reflect.DeepEqual(before, after) || catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE operation='TASK_SPEC_UPDATED'`) != 0 {
					t.Fatal("category move lưu task nửa chừng")
				}
			} else {
				for _, table := range []string{"tasks", "task_requirements", "task_status_history"} {
					if catalogCount(t, f, "SELECT count(*) FROM "+table) != 0 {
						t.Fatal("category move vẫn lưu task")
					}
				}
			}
		})
	}
}
