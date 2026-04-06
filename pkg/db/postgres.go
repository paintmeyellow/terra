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

type Row interface {
	pgx.Row
}

type Rows interface {
	pgx.Rows
}

type Connection interface {
	Ping(ctx context.Context) error
	Close()
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) Row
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

		pool, err := pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			return nil, fmt.Errorf("create pool: %w", err)
		}
		return &pgxConn{pool: pool}, nil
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

type pgxConn struct {
	pool *pgxpool.Pool
}

func (c *pgxConn) QueryRow(ctx context.Context, sql string, args ...any) Row {
	return c.pool.QueryRow(ctx, sql, args...)
}

func (c *pgxConn) Query(ctx context.Context, sql string, args ...any) (Rows, error) {
	return c.pool.Query(ctx, sql, args...)
}

func (c *pgxConn) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	return c.pool.Exec(ctx, sql, arguments...)
}

func (c *pgxConn) Ping(ctx context.Context) error {
	return c.pool.Ping(ctx)
}

func (c *pgxConn) Close() {
	c.pool.Close()
}
