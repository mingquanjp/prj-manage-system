// Package projectsetup cung cấp quyền và dữ liệu dự án trước phân công.
package projectsetup

import (
	"errors"
	"math"
	"strings"
	"unicode/utf8"
)

var (
	ErrValidation             = errors.New("project setup: invalid input")
	ErrUnauthenticated        = errors.New("project setup: unauthenticated")
	ErrPasswordChangeRequired = errors.New("project setup: password change required")
	ErrForbidden              = errors.New("project setup: forbidden")
	ErrNotFound               = errors.New("project setup: not found")
	ErrStale                  = errors.New("project setup: stale data")
	ErrProjectNotEditable     = errors.New("project setup: project not editable")
	ErrTargetIneligible       = errors.New("project setup: target ineligible")
	ErrResponsibilityConflict = errors.New("project setup: responsibility conflict")
	ErrProjectCodeConflict    = errors.New("project setup: duplicate project code")
	ErrGroupNameConflict      = errors.New("project setup: duplicate group name")
	ErrTaskCodeConflict       = errors.New("project setup: duplicate task code")
	ErrSpecFrozen             = errors.New("project setup: specification frozen")
	ErrReferenceConflict      = errors.New("project setup: reference conflict")
	ErrUnavailable            = errors.New("project setup: unavailable")
	ErrPersistence            = errors.New("project setup: persistence")
	// ErrCommitUnknown yêu cầu GET đối soát; caller không tự gửi lại mutation.
	ErrCommitUnknown = errors.New("project setup: commit outcome unknown")
)

// ValidID giới hạn ID theo INTEGER của PostgreSQL, không chấp nhận zero sentinel.
func ValidID(id int) bool { return id > 0 && int64(id) <= math.MaxInt32 }

// ValidText từ chối UTF-8 hỏng và NUL trước khi truyền text vào PostgreSQL.
func ValidText(s string) bool { return utf8.ValidString(s) && !strings.ContainsRune(s, 0) }

// NormalizePage áp mặc định và tìm literal; caller giữ quyền lọc theo resource.
func NormalizePage(actor, page, size int, query string) (int, int, string, error) {
	if !ValidID(actor) {
		return page, size, query, ErrUnauthenticated
	}
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 20
	}
	if !ValidID(page) || size < 1 || size > 100 || !ValidText(query) {
		return page, size, query, ErrValidation
	}
	query = strings.TrimSpace(query)
	if utf8.RuneCountInString(query) > 150 {
		return page, size, query, ErrValidation
	}
	return page, size, query, nil
}
