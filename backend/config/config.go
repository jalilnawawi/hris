package config

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

type Config struct {
	AppPort     string
	DatabaseURL string
	JWTSecret   string
	AccessTTL   time.Duration
	CORSOrigins []string
	RateLimit   float64 // request per detik per IP
	RateBurst   int
}

// Load membaca .env (jika ada) lalu environment. Env yang sudah di-set menang atas .env.
func Load() (*Config, error) {
	loadDotEnv(".env")

	accessTTL, err := time.ParseDuration(get("JWT_ACCESS_TTL", "15m"))
	if err != nil {
		return nil, fmt.Errorf("JWT_ACCESS_TTL: %w", err)
	}
	var rate float64
	var burst int
	if _, err := fmt.Sscan(get("RATE_LIMIT_RPS", "20"), &rate); err != nil {
		return nil, fmt.Errorf("RATE_LIMIT_RPS: %w", err)
	}
	if _, err := fmt.Sscan(get("RATE_LIMIT_BURST", "40"), &burst); err != nil {
		return nil, fmt.Errorf("RATE_LIMIT_BURST: %w", err)
	}

	for _, k := range []string{"DB_HOST", "DB_USER", "DB_PASSWORD", "DB_NAME"} {
		if os.Getenv(k) == "" {
			return nil, fmt.Errorf("%s wajib diisi", k)
		}
	}
	// Harus koneksi session (direct atau session pooler 5432), bukan transaction pooler 6543:
	// migrasi butuh advisory lock dan pgx memakai prepared statement.
	// url.URL meng-escape karakter khusus di password.
	dbURL := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD")),
		Host:     os.Getenv("DB_HOST") + ":" + get("DB_PORT", "5432"),
		Path:     os.Getenv("DB_NAME"),
		RawQuery: "sslmode=" + get("DB_SSLMODE", "require"),
	}

	c := &Config{
		AppPort:     get("APP_PORT", "8000"),
		DatabaseURL: dbURL.String(),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		AccessTTL:   accessTTL,
		CORSOrigins: strings.Split(get("CORS_ORIGINS", "http://localhost:5173"), ","),
		RateLimit:   rate,
		RateBurst:   burst,
	}
	if len(c.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET wajib diisi, minimal 32 karakter")
	}
	return c, nil
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// loadDotEnv: parser KEY=VALUE sederhana. Tidak mendukung multiline atau escape.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, strings.Trim(strings.TrimSpace(v), `"'`))
		}
	}
}
