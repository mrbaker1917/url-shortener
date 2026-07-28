package handler

import (
	"encoding/json"
	"net/http"

	"github.com/mrbaker1917/url-shortener/internal/service"
)

// Handler holds HTTP handlers and their dependencies.
type Handler struct {
	svc service.LinkService
}

// New returns a Handler wired to the given service.
func New(svc service.LinkService) *Handler {
	return &Handler{svc: svc}
}

// Health responds with 200 OK — useful to verify the server is running.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// CreateLink handles POST /api/v1/links.
// TODO: decode JSON body, call svc.CreateShortLink, write JSON response or appropriate errors.
func (h *Handler) CreateLink(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// GetLink handles GET /api/v1/links/{code} — returns link metadata (optional endpoint).
// TODO: call service/repository to fetch link, return JSON.
func (h *Handler) GetLink(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// Redirect handles GET /{code} — redirects to the original URL.
// TODO: call svc.ResolveURL, respond with 302 Found and Location header.
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
