package database

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Pool struct {
	*pgxpool.Pool
}

func New(ctx context.Context, connStr string) (*Pool, error) {
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, err
	}

	pool.Config().MaxConns = 25
	pool.Config().MinConns = 5
	pool.Config().MaxConnLifetime = 30 * time.Minute
	pool.Config().MaxConnIdleTime = 5 * time.Minute
	pool.Config().HealthCheckPeriod = 1 * time.Minute

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}

	log.Println("koneksi database berhasil")
	return &Pool{pool}, nil
}

// Close menutup seluruh koneksi pool secara aman (graceful shutdown).
func (p *Pool) Close() {
	p.Pool.Close()
}
