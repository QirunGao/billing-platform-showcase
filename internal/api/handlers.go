package api

import (
	"encoding/json"
	"net/http"

	"github.com/gaoqirun/billing-platform-showcase/internal/app"
	domainerr "github.com/gaoqirun/billing-platform-showcase/internal/domain/errors"
	"github.com/gaoqirun/billing-platform-showcase/internal/ports"
)

type Handler struct {
	Quotes *app.QuoteService
}

type quotePreviewRequest struct {
	BaseAmountCents     int64  `json:"base_amount_cents"`
	DiscountKind        string `json:"discount_kind"`
	DiscountPercent     *int32 `json:"discount_percent,omitempty"`
	DiscountAmountCents *int64 `json:"discount_amount_cents,omitempty"`
}

func (h *Handler) Healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *Handler) QuotePreview(w http.ResponseWriter, r *http.Request) {
	var in quotePreviewRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeAppError(w, domainerr.Validation(map[string]any{"body": "invalid json"}))
		return
	}

	out, err := h.Quotes.Preview(r.Context(), ports.QuoteRequest{
		BaseAmountCents:     in.BaseAmountCents,
		DiscountKind:        in.DiscountKind,
		DiscountPercent:     in.DiscountPercent,
		DiscountAmountCents: in.DiscountAmountCents,
	})
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]any{
			"final_amount_cents": out.FinalAmountCents,
			"pricing_source":     out.PricingSource,
		},
	})
}

func writeAppError(w http.ResponseWriter, err error) {
	writeJSON(w, domainerr.HTTPStatus(err), map[string]any{
		"error": map[string]any{
			"code":    domainerr.Code(err),
			"message": domainerr.Message(err),
			"details": domainerr.Details(err),
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
