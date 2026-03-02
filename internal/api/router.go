package api

import (
	"net/http"

	"github.com/gaoqirun/billing-platform-showcase/internal/app"
	"github.com/go-chi/chi/v5"
)

// NewRouter wires HTTP routes for the showcase.
func NewRouter(quoteSvc *app.QuoteService) http.Handler {
	r := chi.NewRouter()

	h := &Handler{Quotes: quoteSvc}
	r.Get("/healthz", h.Healthz)
	r.Post("/api/v1/quotes/preview", h.QuotePreview)

	return r
}
