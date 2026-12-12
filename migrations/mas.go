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

// MASVersion là mốc schema lượt giao và phân công thủ công.
const MASVersion = 9

type masDriver struct {
	database.Driver
	db *sql.DB
}

// WithMASPreflight từ chối nguồn phân công legacy hoặc drift trước khi ghi dirty.
// DDL kiểm lại cùng guard dưới khóa; down chỉ dành cho DB case chưa có phân công/Start.
func WithMASPreflight(driver database.Driver, db *sql.DB) database.Driver {
	return &masDriver{Driver: driver, db: db}
}

func (d *masDriver) SetVersion(version int, dirty bool) error {
	if dirty {
		previous, wasDirty, err := d.Driver.Version()
		if err != nil {
			return errors.New("MAS: không đọc được version nguồn")
		}
		if !wasDirty && ((previous == MASVersion-1 && version == MASVersion) || (previous == MASVersion && version == MASVersion-1)) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := checkMAS(ctx, d.db, previous); err != nil {
				return err
			}
		}
	}
	return d.Driver.SetVersion(version, dirty)
}

// CheckMAS chỉ đọc schema và dữ liệu tại head8 sạch, không xuất nội dung dự án.
func CheckMAS(ctx context.Context, db *sql.DB) error {
	return checkMAS(ctx, db, MASVersion-1)
}

func checkMAS(ctx context.Context, db *sql.DB, sourceVersion int) error {
	filename := "000009_manual_assignment.up.sql"
	if sourceVersion == MASVersion {
		filename = "000009_manual_assignment.down.sql"
	}
	source, err := FS.ReadFile(filename)
	if err != nil {
		return errors.New("MAS: không đọc được nguồn guard")
	}
	_, remaining, start := strings.Cut(string(source), "-- MAS-GUARD-BEGIN")
	guard, _, end := strings.Cut(remaining, "-- MAS-GUARD-END")
	if !start || !end || strings.TrimSpace(guard) == "" {
		return errors.New("MAS: nguồn guard không hợp lệ")
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return errors.New("MAS: không mở được snapshot preflight")
	}
	defer tx.Rollback()
	var ready bool
	err = tx.QueryRowContext(ctx, `SELECT count(*)=1 FROM public.schema_migrations WHERE version=$1 AND NOT dirty`, sourceVersion).Scan(&ready)
	if err != nil || !ready {
		return errors.New("MAS: schema nguồn không ở mốc sạch đã hỗ trợ")
	}
	if _, err = tx.ExecContext(ctx, guard); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Message {
			case "MAS: schema hoặc dependency cần review", "MAS: dữ liệu phân công cần mapping được review":
				return errors.New(pgErr.Message)
			}
		}
		return errors.New("MAS: không hoàn tất kiểm schema và dữ liệu preflight")
	}
	if err = tx.Commit(); err != nil {
		return errors.New("MAS: snapshot preflight chưa hoàn tất")
	}
	return nil
}
