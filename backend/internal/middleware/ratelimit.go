package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"hris/internal/pkg/apperror"
	"hris/internal/pkg/response"
)

// RateLimit: token bucket per IP.
// ponytail: limiter in-memory per instance; pindah ke Redis jika API jalan lebih dari satu instance.
func RateLimit(rps float64, burst int) func(http.Handler) http.Handler {
	type entry struct {
		lim  *rate.Limiter
		seen time.Time
	}
	var (
		mu      sync.Mutex
		clients = map[string]*entry{}
	)
	go func() { // buang IP yang tidak aktif 10 menit
		for range time.Tick(time.Minute) {
			mu.Lock()
			for ip, e := range clients {
				if time.Since(e.seen) > 10*time.Minute {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			mu.Lock()
			e, ok := clients[ip]
			if !ok {
				e = &entry{lim: rate.NewLimiter(rate.Limit(rps), burst)}
				clients[ip] = e
			}
			e.seen = time.Now()
			allowed := e.lim.Allow()
			mu.Unlock()
			if !allowed {
				response.Error(w, r, apperror.ErrTooMany)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// clientIP memakai RemoteAddr. Jika API di belakang reverse proxy, set proxy agar
// meneruskan IP asli dan sesuaikan fungsi ini (jangan percaya X-Forwarded-For dari client).
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
