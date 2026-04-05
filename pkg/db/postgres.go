// Package db
package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Connection interface {
	Ping(ctx context.Context) error
	Close()
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Connector func(ctx context.Context) (Connection, error)

func DefaultConnector(connString string) Connector {
	return func(ctx context.Context) (Connection, error) {
		config, err := pgxpool.ParseConfig(connString)
		if err != nil {
			return nil, err
		}
		config.MaxConns = 10
		config.MaxConnLifetime = time.Hour

		return pgxpool.NewWithConfig(ctx, config)
	}
}

type Postgres struct {
	pool Connection
}

func NewPostgres() *Postgres {
	return &Postgres{
		pool: nil,
	}
}

func (p *Postgres) Connection() Connection {
	return p.pool
}

func (p *Postgres) Open(ctx context.Context, conn Connector) error {
	pool, err := conn(ctx)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}
	p.pool = pool

	return nil
}

func (p *Postgres) Close() {
	if p.pool != nil {
		p.pool.Close()
	}
}
