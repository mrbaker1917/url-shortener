package service

import (
	"context"

	"github.com/mrbaker1917/url-shortener/internal/model"
	"github.com/mrbaker1917/url-shortener/internal/repository"
)

// linkService implements LinkService.
type linkService struct {
	repo    repository.LinkRepository
	baseURL string
}

// NewLinkService returns a LinkService backed by the given repository.
func NewLinkService(repo repository.LinkRepository, baseURL string) LinkService {
	return &linkService{repo: repo, baseURL: baseURL}
}

// CreateShortLink validates input, generates a code if needed, and saves the link.
// TODO: implement — validate URL, generate random code (e.g. 6–8 chars), handle custom_code,
// build CreateLinkResponse with ShortURL = baseURL + "/" + code.
func (s *linkService) CreateShortLink(ctx context.Context, req model.CreateLinkRequest) (*model.CreateLinkResponse, error) {
	panic("TODO: implement linkService.CreateShortLink")
}

// ResolveURL looks up a short code and returns the original URL.
// TODO: implement — fetch link, check expiration if set, return URL.
func (s *linkService) ResolveURL(ctx context.Context, code string) (string, error) {
	panic("TODO: implement linkService.ResolveURL")
}
