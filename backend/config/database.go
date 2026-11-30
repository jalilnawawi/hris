package config

import (
	"context"
	"errors"
	"fmt"
	"time"

	"hris/migrations"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 15*time.Second) // Supavisor bisa lambat saat pool pertama kali dibuka
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

const maxTxAttempts = 3

// WithTx menjalankan fn dalam satu transaksi. Commit jika fn sukses, rollback jika error.
// Deadlock (40P01) dan serialization failure (40001) di-retry sampai maxTxAttempts.
// fn bisa dipanggil lebih dari sekali, jadi jangan lakukan efek samping di luar tx di dalamnya.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	var err error
	for attempt := 1; attempt <= maxTxAttempts; attempt++ {
		err = pgx.BeginFunc(ctx, pool, fn)
		if !isRetryable(err) {
			return err
		}
		time.Sleep(time.Duration(attempt*20) * time.Millisecond)
	}
	return err
}

func isRetryable(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (pgErr.Code == "40P01" || pgErr.Code == "40001")
}

// Migrate menjalankan migrasi dari folder migrations/ (embed). direction: "up" atau "down" (satu step).
func Migrate(ctx context.Context, url, direction string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}
	pool, err := NewPool(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	driver, err := migratepgx.WithInstance(db, &migratepgx.Config{})
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if err != nil {
		return err
	}
	// Wajib: driver memegang satu koneksi pool; tanpa Close, pool.Close() menunggu selamanya.
	defer m.Close()
	switch direction {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	default:
		return fmt.Errorf("direction migrasi tidak dikenal: %s", direction)
	}
	if errors.Is(err, migrate.ErrNoChange) {
		return nil
	}
	return err
}
