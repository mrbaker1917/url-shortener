package model

import "time"

// Link represents a shortened URL record.
type Link struct {
	ID        int64      `json:"id"`
	Code      string     `json:"code"`
	URL       string     `json:"url"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// CreateLinkRequest is the JSON body for POST /api/v1/links.
type CreateLinkRequest struct {
	URL        string     `json:"url"`
	CustomCode *string    `json:"custom_code,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// CreateLinkResponse is returned after creating a link.
type CreateLinkResponse struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	ShortURL  string    `json:"short_url"`
	CreatedAt time.Time `json:"created_at"`
}
