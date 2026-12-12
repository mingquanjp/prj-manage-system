package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	ma "ai-staffing/internal/service/manualassignment"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestMASConfirmPreservesDriverFailureAtAccessBoundary(t *testing.T) {
	for _, operation := range []string{"actor", "project"} {
		for _, code := range []string{"08006", "53300", "57P01"} {
			t.Run(operation+"/"+code, func(t *testing.T) {
				tx := &masBoundaryErrorTx{failProject: operation == "project", failure: errors.Join(context.Canceled, &pgconn.PgError{Code: code, Severity: "ERROR"})}
				repo, err := NewManualAssignmentRepository(masBoundaryErrorDB{tx: tx}, time.Second)
				if err != nil {
					t.Fatal(err)
				}
				cmd, err := ma.PrepareConfirm(ma.ConfirmInput{ActorID: 10, ProjectID: 1, Key: "11111111-1111-4111-8111-111111111111", Items: []ma.DraftItem{{TaskID: 2, EmployeeID: 30, SpecFingerprint: strings.Repeat("a", 64), SkillFingerprint: strings.Repeat("b", 64)}}})
				if err != nil {
					t.Fatal(err)
				}
				_, err = repo.Confirm(t.Context(), cmd)
				if !tx.injected || !errors.Is(err, ma.ErrUnavailable) || errors.Is(err, context.Canceled) {
					t.Fatal("lỗi driver ở phép đọc quyền bị mất nguồn hoặc coi là request hủy")
				}
			})
		}
	}
}
