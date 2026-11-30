package apperror

import "net/http"

// Error adalah error yang aman dikirim ke client. Error lain dianggap 500.
type Error struct {
	Status  int
	Message string
	Errors  map[string]string // hanya untuk 422
}

func (e *Error) Error() string { return e.Message }

func New(status int, message string) *Error { return &Error{Status: status, Message: message} }

// Validation: 422 dengan pesan per field. Key = nama field camelCase.
func Validation(errs map[string]string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Message: "Validasi gagal", Errors: errs}
}

// NotFound: "Data <name> tidak ditemukan".
func NotFound(name string) *Error {
	return New(http.StatusNotFound, "Data "+name+" tidak ditemukan")
}

var (
	ErrUnauthorized = New(http.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa")
	ErrForbidden    = New(http.StatusForbidden, "Tidak punya akses")
	ErrTooMany      = New(http.StatusTooManyRequests, "Terlalu banyak request, coba lagi nanti")
	ErrInternal     = New(http.StatusInternalServerError, "Terjadi kesalahan pada server")
)
