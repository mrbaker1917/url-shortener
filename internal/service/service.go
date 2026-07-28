package service

import (
	"context"

	"github.com/mrbaker1917/url-shortener/internal/model"
)

// LinkService defines business logic for URL shortening.
type LinkService interface {
	// CreateShortLink validates the URL, generates or uses a custom code, and persists the link.
	CreateShortLink(ctx context.Context, req model.CreateLinkRequest) (*model.CreateLinkResponse, error)

	// ResolveURL returns the original URL for a given short code.
	ResolveURL(ctx context.Context, code string) (string, error)
}
