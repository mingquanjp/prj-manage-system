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

// PSTVersion là mốc schema thiết lập dự án và đặc tả công việc.
const PSTVersion = 8

type pstDriver struct {
	database.Driver
	db *sql.DB
}

// WithPSTPreflight từ chối nguồn có dữ liệu hoặc drift trước khi ghi dirty.
// DDL kiểm lại cùng guard dưới khóa; down chỉ dành cho DB case rỗng.
func WithPSTPreflight(driver database.Driver, db *sql.DB) database.Driver {
	return &pstDriver{Driver: driver, db: db}
}

func (d *pstDriver) SetVersion(version int, dirty bool) error {
	if dirty {
		previous, wasDirty, err := d.Driver.Version()
		if err != nil {
			return errors.New("PST: không đọc được version nguồn")
		}
		if !wasDirty && ((previous == PSTVersion-1 && version == PSTVersion) || (previous == PSTVersion && version == PSTVersion-1)) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := checkPST(ctx, d.db, previous); err != nil {
				return err
			}
		}
	}
	return d.Driver.SetVersion(version, dirty)
}

// CheckPST chỉ đọc schema và dữ liệu tại head7 sạch, không xuất nội dung dự án.
func CheckPST(ctx context.Context, db *sql.DB) error {
	return checkPST(ctx, db, PSTVersion-1)
}

func checkPST(ctx context.Context, db *sql.DB, sourceVersion int) error {
	filename := "000008_project_setup.up.sql"
	if sourceVersion == PSTVersion {
		filename = "000008_project_setup.down.sql"
	}
	source, err := FS.ReadFile(filename)
	if err != nil {
		return errors.New("PST: không đọc được nguồn guard")
	}
	_, remaining, start := strings.Cut(string(source), "-- PST-GUARD-BEGIN")
	guard, _, end := strings.Cut(remaining, "-- PST-GUARD-END")
	if !start || !end || strings.TrimSpace(guard) == "" {
		return errors.New("PST: nguồn guard không hợp lệ")
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return errors.New("PST: không mở được snapshot preflight")
	}
	defer tx.Rollback()
	var ready bool
	err = tx.QueryRowContext(ctx, `SELECT count(*)=1 FROM public.schema_migrations WHERE version=$1 AND NOT dirty`, sourceVersion).Scan(&ready)
	if err != nil || !ready {
		return errors.New("PST: schema nguồn không ở mốc sạch đã hỗ trợ")
	}
	if _, err = tx.ExecContext(ctx, guard); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Message {
			case "PST: schema hoặc dependency cần review", "PST: dữ liệu dự án cần mapping được review":
				return errors.New(pgErr.Message)
			}
		}
		return errors.New("PST: không hoàn tất kiểm schema và dữ liệu preflight")
	}
	if err = tx.Commit(); err != nil {
		return errors.New("PST: snapshot preflight chưa hoàn tất")
	}
	return nil
}
