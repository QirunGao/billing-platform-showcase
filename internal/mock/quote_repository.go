package mock

import (
	"context"
	"strings"

	"github.com/gaoqirun/billing-platform-showcase/internal/domain/receipts"
	"github.com/gaoqirun/billing-platform-showcase/internal/ports"
)

// QuoteRepository is an in-memory mock that simulates pricing behavior.
type QuoteRepository struct{}

func (r *QuoteRepository) PreviewQuote(_ context.Context, req ports.QuoteRequest) (ports.QuotePreview, error) {
	final, err := receipts.FinalAmountCents(receipts.CalcInput{
		BaseAmountCents:     req.BaseAmountCents,
		DiscountKind:        receipts.DiscountKind(strings.TrimSpace(req.DiscountKind)),
		DiscountPercent:     req.DiscountPercent,
		DiscountAmountCents: req.DiscountAmountCents,
	})
	if err != nil {
		return ports.QuotePreview{}, err
	}
	return ports.QuotePreview{FinalAmountCents: final, PricingSource: "mock"}, nil
}
