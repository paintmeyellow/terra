// Package repository
package repository

import (
	"context"
	"time"

	"github.com/paintmeyellow/terra/pkg/db"
)

//mockery:generate: true
type Row interface {
	db.Row
}

//mockery:generate: true
type Rows interface {
	db.Rows
}

//mockery:generate: true
type Connection interface {
	db.Connection
}

type HealthRepository struct {
	db Connection
}

func NewHealthRepository(conn Connection) *HealthRepository {
	return &HealthRepository{db: conn}
}

func (repo *HealthRepository) CheckDB(ctx context.Context) (time.Time, error) {
	var now time.Time
	err := repo.db.QueryRow(ctx, "select now()").Scan(&now)
	return now, err
}
