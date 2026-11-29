package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

func abortCanceledRequest(r *http.Request, err error) {
	if r.Context().Err() != context.Canceled {
		return
	}
	// Chỉ bỏ lỗi hủy thuần; lỗi ghép có thể chứa lỗi DB hoặc kết quả commit chưa rõ.
	for err != nil {
		if err == context.Canceled {
			slog.DebugContext(r.Context(), "request bị hủy", "code", "REQUEST_CANCELED", "request_id", middleware.GetReqID(r.Context()))
			// Ngắt response để net/http không tự gửi 200 rỗng khi connection vẫn còn mở.
			panic(http.ErrAbortHandler)
		}
		err = errors.Unwrap(err)
	}
}
