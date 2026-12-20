//go:build integration

package authdb

import (
	"context"
	"fmt"
	"testing"
	"time"

	"ai-staffing/internal/service/auth"
	"ai-staffing/migrations"
	"golang.org/x/crypto/bcrypt"
)

const FixturePassword = "Only synthetic auth repository fixture"

type Fixture struct {
	DB           *Case
	PasswordHash string
	positionID   int
	nextAccount  int
	legacy       bool
}

type Account struct {
	UserID       int
	EmployeeID   int
	EmployeeCode string
	Fullname     string
}

type AccountOptions struct {
	Email              string
	LegacyRole         string
	UserStatus         string
	EmploymentStatus   string
	Roles              []string
	MustChangePassword bool
	WithoutEmployee    bool
}

func NewFixture(t *testing.T) *Fixture {
	return newFixture(t, 0, false)
}

// NewLegacyFixture chỉ dựng schema lịch sử để kiểm dữ liệu lỗi vốn bị M2 chặn.
func NewLegacyFixture(t *testing.T, version uint) *Fixture {
	t.Helper()
	if version < 3 || version > migrations.M1Version {
		t.Fatal("fixture legacy chỉ hỗ trợ auth v3 hoặc M1")
	}
	return newFixture(t, version, true)
}

// NewFixtureAtVersion dựng tài khoản theo định dạng M2 trở đi tại một mốc lịch sử.
// Không dùng helper này để tái hiện username của schema legacy trước M2.
func NewFixtureAtVersion(t *testing.T, version uint) *Fixture {
	t.Helper()
	if version < migrations.M2Version || version > migrations.TaskCodeVersion {
		t.Fatal("fixture định dạng hiện hành chỉ hỗ trợ mốc M2 đến mã task")
	}
	return newFixture(t, version, false)
}

func newFixture(t *testing.T, version uint, legacy bool) *Fixture {
	t.Helper()
	db := NewCase(t)
	m := db.OpenMigrator(t, migrations.FS)
	if version == 0 {
		Require(t, "nâng fixture đến head hiện hành", m.Up())
	} else {
		Require(t, "dựng fixture lịch sử", m.Migrate(version))
	}
	m.Close(t)

	hash, err := bcrypt.GenerateFromPassword([]byte(FixturePassword), bcrypt.DefaultCost)
	Require(t, "tạo hash fixture", err)
	f := &Fixture{DB: db, PasswordHash: string(hash), legacy: legacy}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = db.Conn.QueryRow(ctx, `INSERT INTO public.positions(position_name)
 VALUES ('Fixture position') RETURNING position_id`).Scan(&f.positionID)
	Require(t, "tạo vị trí fixture", err)
	return f
}

func (f *Fixture) AddAccount(t *testing.T, opts AccountOptions) Account {
	t.Helper()
	if opts.LegacyRole == "" {
		opts.LegacyRole = "EMPLOYEE"
	}
	if opts.UserStatus == "" {
		opts.UserStatus = "ACTIVE"
	}
	if opts.EmploymentStatus == "" {
		opts.EmploymentStatus = "ACTIVE"
	}

	f.nextAccount++
	n := f.nextAccount
	account := Account{UserID: 100 + n}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := f.DB.Conn.Begin(ctx)
	Require(t, "bắt đầu giao dịch fixture", err)
	defer tx.Rollback(ctx)
	if f.legacy {
		_, err = tx.Exec(ctx, `INSERT INTO public.users
 (user_id, username, password_hash, system_role, status, must_change_password)
 OVERRIDING SYSTEM VALUE VALUES ($1,$2,$3,$4,$5,$6)`,
			account.UserID, fmt.Sprintf("fixture-%d", n), f.PasswordHash,
			opts.LegacyRole, opts.UserStatus, opts.MustChangePassword)
	} else {
		_, err = tx.Exec(ctx, `INSERT INTO public.users
 (user_id, password_hash, system_role, status, must_change_password)
 OVERRIDING SYSTEM VALUE VALUES ($1,$2,$3,$4,$5)`,
			account.UserID, f.PasswordHash, opts.LegacyRole, opts.UserStatus, opts.MustChangePassword)
	}
	Require(t, "tạo user fixture", err)

	if !opts.WithoutEmployee {
		account.EmployeeID = 1000 + n
		account.EmployeeCode = fmt.Sprintf("FIX-%d", n)
		account.Fullname = fmt.Sprintf("Fixture %d", n)
		_, err = tx.Exec(ctx, `INSERT INTO public.employees
 (employee_id, user_id, employee_code, fullname, email, position_id, employment_status)
 OVERRIDING SYSTEM VALUE VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			account.EmployeeID, account.UserID, account.EmployeeCode, account.Fullname,
			opts.Email, f.positionID, opts.EmploymentStatus)
		Require(t, "tạo employee fixture", err)
	}

	for _, role := range opts.Roles {
		_, err = tx.Exec(ctx, `INSERT INTO public.user_roles(user_id,role_code) VALUES ($1,$2)`, account.UserID, role)
		Require(t, "tạo role fixture", err)
	}
	Require(t, "commit tài khoản fixture", tx.Commit(ctx))
	return account
}

func (f *Fixture) AddSession(t *testing.T, userID int, hash auth.SessionHash, created, expires time.Time, revoked *time.Time) int {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var id int
	err := f.DB.Conn.QueryRow(ctx, `INSERT INTO public.auth_sessions
 (user_id, token_hash, created_at, expires_at, revoked_at)
 VALUES ($1,$2,$3,$4,$5) RETURNING session_id`, userID, hash[:], created, expires, revoked).Scan(&id)
	Require(t, "tạo phiên fixture", err)
	return id
}
