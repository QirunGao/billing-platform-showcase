package receipts

import "github.com/gaoqirun/billing-platform-showcase/internal/config"

type SettlementMethod string

const (
	SettlementCash    SettlementMethod = config.SettlementMethodCash
	SettlementBalance SettlementMethod = config.SettlementMethodBalance
)

// Valid reports whether the settlement method is recognized.
func (m SettlementMethod) Valid() bool {
	switch m {
	case SettlementCash, SettlementBalance:
		return true
	default:
		return false
	}
}

type ReceiptCategory string

const (
	ReceiptCategoryNormal  ReceiptCategory = config.ReceiptCategoryNormal
	ReceiptCategoryGift    ReceiptCategory = config.ReceiptCategoryGift
	ReceiptCategoryDeposit ReceiptCategory = config.ReceiptCategoryDeposit
)

// Valid reports whether the receipt category is recognized.
func (c ReceiptCategory) Valid() bool {
	switch c {
	case ReceiptCategoryNormal, ReceiptCategoryGift, ReceiptCategoryDeposit:
		return true
	default:
		return false
	}
}
