package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mrbaker1917/url-shortener/internal/model"
)

var ErrNotFound = errors.New("link not found")
var ErrAlreadyExists = errors.New("link already exists")

// PostgresLinkRepository implements LinkRepository using PostgreSQL.
type PostgresLinkRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresLinkRepository returns a repository backed by the given connection pool.
func NewPostgresLinkRepository(pool *pgxpool.Pool) *PostgresLinkRepository {
	return &PostgresLinkRepository{pool: pool}
}

// Create inserts a new link into the database.
func (r *PostgresLinkRepository) Create(ctx context.Context, link *model.Link) error {
	err := r.pool.QueryRow(ctx, `
	INSERT INTO links (code, url, expires_at) 
	VALUES ($1, $2, $3)
	RETURNING id, created_at
	`, link.Code, link.URL, link.ExpiresAt).Scan(&link.ID, &link.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAlreadyExists
		}
		return err
	}
	return nil
}

// GetByCode fetches a link by its short code.
func (r *PostgresLinkRepository) GetByCode(ctx context.Context, code string) (*model.Link, error) {
	row := r.pool.QueryRow(ctx, `
	SELECT id, code, url, created_at, expires_at 
	FROM links 
	WHERE code = $1
	`, code)
	var link model.Link
	err := row.Scan(&link.ID, &link.Code, &link.URL, &link.CreatedAt, &link.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &link, nil
}
