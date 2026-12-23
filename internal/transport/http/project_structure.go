package http

import (
	"context"
	"net/http"

	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	"github.com/go-chi/chi/v5"
)

type projectStructureUseCase interface {
	Groups(context.Context, st.Query) (st.GroupPage, error)
	CreateGroup(context.Context, st.GroupCommand) (st.Group, error)
	UpdateGroup(context.Context, st.GroupCommand) (st.Group, error)
	Tasks(context.Context, st.Query) (st.TaskPage, error)
	Task(context.Context, st.Query) (st.TaskDetail, error)
	CreateTask(context.Context, st.TaskCommand) (st.TaskDetail, error)
	UpdateTask(context.Context, st.TaskCommand) (st.TaskDetail, error)
}

func registerProjectStructureItemRoutes(router chi.Router, sessions sessionAuthenticator, s projectStructureUseCase, p authProtection, execution AuthServices) {
	if s != nil {
		router.Route("/api/task-groups", func(r chi.Router) {
			r.Use(serverAuthRequestID, recoverAuth, catalogNoStore, authenticateSession(sessions))
			r.Patch("/{id}", projectStructureHandler(s, p, "update-group"))
			projectRouteErrors(r)
		})
	}
	if s == nil && execution.TaskSubmissionReads == nil {
		return
	}
	router.Route("/api/tasks", func(r chi.Router) {
		r.Use(serverAuthRequestID, recoverAuth, catalogNoStore, authenticateSession(sessions))
		if s != nil {
			r.Get("/{id}", projectStructureHandler(s, p, "task"))
			r.Patch("/{id}", projectStructureHandler(s, p, "update-task"))
		}
		if execution.TaskSubmissionReads != nil {
			r.Get("/{id}/submissions", taskExecutionHandler(execution, p, "submissions"))
		}
		projectRouteErrors(r)
	})
}

func projectStructureHandler(s projectStructureUseCase, p authProtection, operation string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := sessionFromRequest(r)
		if !ok {
			writeProjectError(w, r, ps.ErrUnauthenticated)
			return
		}
		mutation := operation == "create-group" || operation == "update-group" || operation == "create-task" || operation == "update-task"
		if mutation && !p.allowsMutation(r, session.secret) {
			writeProjectError(w, r, ps.ErrForbidden)
			return
		}
		kind := "item"
		if operation == "groups" || operation == "tasks" {
			kind = operation
		}
		q, err := parseProjectQuery(r.URL.RawQuery, kind)
		if err != nil {
			writeProjectError(w, r, err)
			return
		}
		id, err := parseCatalogID(chi.URLParam(r, "id"))
		if err != nil {
			writeProjectError(w, r, ps.ErrValidation)
			return
		}
		query := st.Query{ActorID: session.principal.UserID, Page: q.Page, PageSize: q.PageSize, Search: q.Search, Status: q.Status, GroupID: q.GroupID}
		if operation == "task" || operation == "update-task" || operation == "update-group" {
			query.ID = id
		} else {
			query.ProjectID = id
		}
		switch operation {
		case "groups":
			page, err := s.Groups(r.Context(), query)
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			writeAuthJSON(w, http.StatusOK, projectGroupPageDTO(page))
		case "tasks":
			page, err := s.Tasks(r.Context(), query)
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			writeAuthJSON(w, http.StatusOK, projectTaskPageDTO(page))
		case "task":
			task, err := s.Task(r.Context(), query)
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			writeAuthJSON(w, http.StatusOK, projectTaskDTO(task))
		case "create-group", "update-group":
			body, ok := projectRequestBody(w, r)
			if !ok {
				return
			}
			update := operation == "update-group"
			command, err := decodeProjectGroup(body, update)
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			command.ActorID, command.ProjectID, command.ID = query.ActorID, query.ProjectID, query.ID
			var group st.Group
			status := http.StatusCreated
			if update {
				group, err = s.UpdateGroup(r.Context(), command)
				status = http.StatusOK
			} else {
				group, err = s.CreateGroup(r.Context(), command)
			}
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			writeAuthJSON(w, status, projectGroupDTO(group))
		case "create-task", "update-task":
			body, ok := projectRequestBody(w, r)
			if !ok {
				return
			}
			update := operation == "update-task"
			command, err := decodeProjectTask(body, update)
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			command.ActorID, command.ProjectID, command.ID = query.ActorID, query.ProjectID, query.ID
			var task st.TaskDetail
			status := http.StatusCreated
			if update {
				task, err = s.UpdateTask(r.Context(), command)
				status = http.StatusOK
			} else {
				task, err = s.CreateTask(r.Context(), command)
			}
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			writeAuthJSON(w, status, projectTaskDTO(task))
		}
	}
}
