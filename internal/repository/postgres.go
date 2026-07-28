package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mrbaker1917/url-shortener/internal/model"
)

var ErrNotFound = errors.New("link not found")

// PostgresLinkRepository implements LinkRepository using PostgreSQL.
type PostgresLinkRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresLinkRepository returns a repository backed by the given connection pool.
func NewPostgresLinkRepository(pool *pgxpool.Pool) *PostgresLinkRepository {
	return &PostgresLinkRepository{pool: pool}
}

// Create inserts a new link into the database.
// TODO: implement INSERT and handle unique constraint violations on code.
func (r *PostgresLinkRepository) Create(ctx context.Context, link *model.Link) error {
	panic("TODO: implement PostgresLinkRepository.Create")
}

// GetByCode fetches a link by its short code.
// TODO: implement SELECT; return ErrNotFound when no row matches.
func (r *PostgresLinkRepository) GetByCode(ctx context.Context, code string) (*model.Link, error) {
	panic("TODO: implement PostgresLinkRepository.GetByCode")
}
