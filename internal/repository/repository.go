package repository

import (
	"context"

	"github.com/mrbaker1917/url-shortener/internal/model"
)

// LinkRepository defines persistence operations for links.
type LinkRepository interface {
	// Create inserts a new link. Returns an error if code already exists.
	Create(ctx context.Context, link *model.Link) error

	// GetByCode returns a link by its short code. Returns ErrNotFound if missing.
	GetByCode(ctx context.Context, code string) (*model.Link, error)
}
