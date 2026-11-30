package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/internal/pkg/apperror"
	"hris/internal/pkg/jwtutil"
	"hris/internal/pkg/response"
)

type ctxKey struct{}

// UserID mengambil user ID dari context yang di-set oleh Auth. "" jika tidak login.
func UserID(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// Auth memvalidasi header `Authorization: Bearer <jwt>` dan menaruh user ID di context.
func Auth(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || token == "" {
				response.Error(w, r, apperror.ErrUnauthorized)
				return
			}
			userID, err := jwtutil.Parse(secret, token)
			if err != nil {
				response.Error(w, r, apperror.ErrUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, userID)))
		})
	}
}

// Permission mengecek user (dari Auth) punya permission code lewat role-nya (RULES #8).
// Dicek ke DB tiap request, jadi perubahan role, permission, dan is_active langsung berlaku.
// User nonaktif dianggap tidak login (401) supaya frontend memaksa logout.
func Permission(pool *pgxpool.Pool, code string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var active, allowed bool
			err := pool.QueryRow(r.Context(),
				`SELECT u.is_active IS TRUE,
				        EXISTS (SELECT 1 FROM role_permissions rp
				                JOIN permissions p ON p.id = rp.permission_id
				                WHERE rp.role_id = u.role_id AND p.code = $2)
				 FROM users u WHERE u.id = $1`,
				UserID(r.Context()), code).Scan(&active, &allowed)
			switch {
			case errors.Is(err, pgx.ErrNoRows), err == nil && !active:
				response.Error(w, r, apperror.ErrUnauthorized)
			case err != nil:
				response.Error(w, r, err)
			case !allowed:
				response.Error(w, r, apperror.ErrForbidden)
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}
