package response

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"hris/internal/pkg/apperror"
)

type body struct {
	Status    int               `json:"status"`
	Message   string            `json:"message"`
	Data      any               `json:"data,omitempty"`
	Errors    map[string]string `json:"errors,omitempty"`
	Page      int               `json:"page,omitempty"`
	PerPage   int               `json:"perPage,omitempty"`
	LastPage  *int              `json:"lastPage,omitempty"`
	TotalData *int              `json:"totalData,omitempty"`
}

func write(w http.ResponseWriter, b body) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(b.Status)
	_ = json.NewEncoder(w).Encode(b)
}

// JSON: single atau list data. data nil = tanpa key "data".
func JSON(w http.ResponseWriter, status int, message string, data any) {
	write(w, body{Status: status, Message: message, Data: data})
}

// Paginated: list data dengan meta paginasi. total = jumlah seluruh baris.
func Paginated[T any](w http.ResponseWriter, message string, data []T, page, perPage, total int) {
	if data == nil {
		data = []T{} // list kosong tetap "data": []
	}
	lastPage := (total + perPage - 1) / perPage
	write(w, body{
		Status: http.StatusOK, Message: message, Data: data,
		Page: page, PerPage: perPage, LastPage: &lastPage, TotalData: &total,
	})
}

// Error: *apperror.Error dikirim apa adanya, error lain di-log lalu dikirim 500.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		slog.ErrorContext(r.Context(), "unhandled error", "err", err, "method", r.Method, "path", r.URL.Path)
		appErr = apperror.ErrInternal
	}
	write(w, body{Status: appErr.Status, Message: appErr.Message, Errors: appErr.Errors})
}
