package migrations

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4/database"
	"github.com/jackc/pgx/v5/pgconn"
)

// ExecutionVersion là mốc schema nhật ký theo lượt giao và lần nộp kết quả.
const ExecutionVersion = 11

type executionDriver struct {
	database.Driver
	db *sql.DB
}

// WithExecutionPreflight từ chối nguồn thực hiện legacy hoặc drift trước khi ghi dirty.
// DDL kiểm lại cùng guard dưới khóa; down chỉ dành cho DB case chưa có dữ liệu thực hiện.
func WithExecutionPreflight(driver database.Driver, db *sql.DB) database.Driver {
	return &executionDriver{Driver: driver, db: db}
}

func (d *executionDriver) SetVersion(version int, dirty bool) error {
	if dirty {
		previous, wasDirty, err := d.Driver.Version()
		if err != nil {
			return errors.New("TEX: không đọc được version nguồn")
		}
		if !wasDirty && ((previous == ExecutionVersion-1 && version == ExecutionVersion) || (previous == ExecutionVersion && version == ExecutionVersion-1)) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := checkExecution(ctx, d.db, previous); err != nil {
				return err
			}
		}
	}
	return d.Driver.SetVersion(version, dirty)
}

// CheckExecution chỉ đọc schema và dữ liệu tại head10 sạch, không xuất nội dung công việc.
func CheckExecution(ctx context.Context, db *sql.DB) error {
	return checkExecution(ctx, db, ExecutionVersion-1)
}

func checkExecution(ctx context.Context, db *sql.DB, sourceVersion int) error {
	filename := "000011_task_execution.up.sql"
	if sourceVersion == ExecutionVersion {
		filename = "000011_task_execution.down.sql"
	}
	source, err := FS.ReadFile(filename)
	if err != nil {
		return errors.New("TEX: không đọc được nguồn guard")
	}
	_, remaining, start := strings.Cut(string(source), "-- TEX-GUARD-BEGIN")
	guard, _, end := strings.Cut(remaining, "-- TEX-GUARD-END")
	if !start || !end || strings.TrimSpace(guard) == "" {
		return errors.New("TEX: nguồn guard không hợp lệ")
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return errors.New("TEX: không mở được snapshot preflight")
	}
	defer tx.Rollback()
	var ready bool
	err = tx.QueryRowContext(ctx, `SELECT count(*)=1 AND COALESCE(bool_and(version=$1 AND NOT dirty),false)
 FROM public.schema_migrations`, sourceVersion).Scan(&ready)
	if err != nil || !ready {
		return errors.New("TEX: schema nguồn không ở mốc sạch đã hỗ trợ")
	}
	if _, err = tx.ExecContext(ctx, guard); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Message {
			case "TEX: schema hoặc dependency cần review", "TEX: dữ liệu thực hiện cần mapping được review":
				return errors.New(pgErr.Message)
			}
		}
		return errors.New("TEX: không hoàn tất kiểm schema và dữ liệu preflight")
	}
	if err = tx.Commit(); err != nil {
		return errors.New("TEX: snapshot preflight chưa hoàn tất")
	}
	return nil
}
