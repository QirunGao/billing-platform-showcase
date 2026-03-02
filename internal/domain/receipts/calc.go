package receipts

import (
	"fmt"

	"github.com/gaoqirun/billing-platform-showcase/internal/config"
	domainerr "github.com/gaoqirun/billing-platform-showcase/internal/domain/errors"
)

type DiscountKind string

const (
	DiscountNone    DiscountKind = config.DiscountKindNone
	DiscountPercent DiscountKind = config.DiscountKindPercent
	DiscountAmount  DiscountKind = config.DiscountKindAmount
)

// CalcInput defines inputs for final amount calculation.
type CalcInput struct {
	BaseAmountCents     int64
	DiscountKind        DiscountKind
	DiscountPercent     *int32
	DiscountAmountCents *int64
}

// FinalAmountCents validates discounts and returns the final amount.
func FinalAmountCents(in CalcInput) (int64, error) {
	if in.BaseAmountCents < 0 {
		return 0, domainerr.Validation(map[string]any{"base_amount_cents": "must be >= 0"})
	}

	switch in.DiscountKind {
	case DiscountNone:
		if in.DiscountPercent != nil || in.DiscountAmountCents != nil {
			return 0, domainerr.Validation(map[string]any{
				"discount_kind":         "none requires discount_percent and discount_amount_cents to be omitted",
				"discount_percent":      "must be omitted when kind=none",
				"discount_amount_cents": "must be omitted when kind=none",
			})
		}
		return in.BaseAmountCents, nil

	case DiscountPercent:
		if in.DiscountPercent == nil {
			return 0, domainerr.Validation(map[string]any{"discount_percent": "required when kind=percent"})
		}
		if in.DiscountAmountCents != nil {
			return 0, domainerr.Validation(map[string]any{"discount_amount_cents": "must be omitted when kind=percent"})
		}
		if *in.DiscountPercent < config.DiscountPercentMin || *in.DiscountPercent > config.DiscountPercentMax {
			return 0, domainerr.Validation(map[string]any{"discount_percent": fmt.Sprintf("must be %d..%d", config.DiscountPercentMin, config.DiscountPercentMax)})
		}
		disc := in.BaseAmountCents * int64(*in.DiscountPercent) / 100
		final := in.BaseAmountCents - disc
		if final < 0 {
			final = 0
		}
		return final, nil

	case DiscountAmount:
		if in.DiscountAmountCents == nil {
			return 0, domainerr.Validation(map[string]any{"discount_amount_cents": "required when kind=amount"})
		}
		if in.DiscountPercent != nil {
			return 0, domainerr.Validation(map[string]any{"discount_percent": "must be omitted when kind=amount"})
		}
		if *in.DiscountAmountCents < 0 {
			return 0, domainerr.Validation(map[string]any{"discount_amount_cents": "must be >= 0"})
		}
		if *in.DiscountAmountCents > in.BaseAmountCents {
			return 0, domainerr.Validation(map[string]any{
				"discount_amount_cents": fmt.Sprintf("must be <= base_amount_cents (%d)", in.BaseAmountCents),
			})
		}
		return in.BaseAmountCents - *in.DiscountAmountCents, nil

	default:
		return 0, domainerr.Validation(map[string]any{"discount_kind": "must be one of " + config.DiscountKindAllowList})
	}
}
