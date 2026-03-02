package receipts

import "time"

// DepositFields holds deposit-related fields of a receipt.
type DepositFields struct {
	DepositValid     bool
	DepositUsed      bool
	DepositExpiresOn *time.Time
}

// ValidateDepositFields validates deposit fields against the receipt category.
func ValidateDepositFields(category ReceiptCategory, fields DepositFields) error {
	if category == ReceiptCategoryDeposit {
		if fields.DepositExpiresOn == nil {
			return &DepositInvariantError{
				Message: "deposit_expires_on required when category=deposit",
			}
		}
		return nil
	}

	if fields.DepositValid || fields.DepositUsed || fields.DepositExpiresOn != nil {
		return &DepositInvariantError{
			Message: "deposit fields must not be set for non-deposit receipts",
		}
	}
	return nil
}

// DepositValidByDate reports whether a deposit is valid based on expiry date.
func DepositValidByDate(expiresOn *time.Time, now time.Time) bool {
	if expiresOn == nil {
		return false
	}
	exp := ServiceDateOnly(*expiresOn)
	today := ServiceDateOnly(now)
	return !exp.Before(today)
}

// DepositInvariantError represents a deposit invariant violation.
type DepositInvariantError struct {
	Message string
}

// Error formats the invariant error message.
func (e *DepositInvariantError) Error() string {
	return "deposit invariant violated: " + e.Message
}
