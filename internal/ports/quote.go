package ports

import "context"

// QuoteRequest defines the public quote preview input.
type QuoteRequest struct {
	BaseAmountCents     int64
	DiscountKind        string
	DiscountPercent     *int32
	DiscountAmountCents *int64
}

// QuotePreview is the response object returned by the service.
type QuotePreview struct {
	FinalAmountCents int64
	PricingSource    string
}

// QuoteRepository abstracts quote computation data source.
type QuoteRepository interface {
	PreviewQuote(ctx context.Context, req QuoteRequest) (QuotePreview, error)
}
