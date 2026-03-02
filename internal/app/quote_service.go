package app

import (
	"context"
	"strings"

	domainerr "github.com/gaoqirun/billing-platform-showcase/internal/domain/errors"
	"github.com/gaoqirun/billing-platform-showcase/internal/domain/receipts"
	"github.com/gaoqirun/billing-platform-showcase/internal/ports"
)

// QuoteService provides a public demo use case backed by interfaces.
type QuoteService struct {
	repo ports.QuoteRepository
}

func NewQuoteService(repo ports.QuoteRepository) *QuoteService {
	return &QuoteService{repo: repo}
}

func (s *QuoteService) Preview(ctx context.Context, req ports.QuoteRequest) (ports.QuotePreview, error) {
	kind := receipts.DiscountKind(strings.TrimSpace(req.DiscountKind))
	_, err := receipts.FinalAmountCents(receipts.CalcInput{
		BaseAmountCents:     req.BaseAmountCents,
		DiscountKind:        kind,
		DiscountPercent:     req.DiscountPercent,
		DiscountAmountCents: req.DiscountAmountCents,
	})
	if err != nil {
		return ports.QuotePreview{}, err
	}

	if s.repo == nil {
		return ports.QuotePreview{}, domainerr.InternalUnexpected("quote repository not configured")
	}
	return s.repo.PreviewQuote(ctx, req)
}
