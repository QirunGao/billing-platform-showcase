package config

const (
	IdempotencyEndpointMaxLen = 200
	IdempotencyKeyMaxLen      = 512

	DefaultPlaymatePayoutBps int32 = 8000
	PayoutRateBpsMin         int32 = 0
	PayoutRateBpsMax         int32 = 10000

	DiscountPercentMin int32 = 0
	DiscountPercentMax int32 = 100

	CustomerDisplayNameMinLen = 1
	CustomerDisplayNameMaxLen = 64
	CustomerTopUpMinCents     = 1
	CustomerTopUpMaxCents     = 1_000_000_000

	UsernameMinLen    = 3
	UsernameMaxLen    = 64
	PasswordMinLen    = 8
	PasswordMaxLen    = 128
	DisplayNameMinLen = 1
	DisplayNameMaxLen = 64

	RoleAdmin    = "admin"
	RoleCashier  = "cashier"
	RolePlaymate = "playmate"

	UserStatusActive   = "active"
	UserStatusDisabled = "disabled"

	SettlementMethodCash    = "cash"
	SettlementMethodBalance = "balance"

	ReceiptCategoryNormal  = "normal"
	ReceiptCategoryGift    = "gift"
	ReceiptCategoryDeposit = "deposit"

	DiscountKindNone    = "none"
	DiscountKindPercent = "percent"
	DiscountKindAmount  = "amount"

	SettlementMethodAllowList = "cash|balance"
	ReceiptCategoryAllowList  = "normal|gift|deposit"
	DiscountKindAllowList     = "none|percent|amount"
	RoleAllowList             = "admin|cashier|playmate"
	StatusAllowList           = "active|disabled"

	ReceiptEventVersion          = 1
	ReceiptEventCreated          = "created"
	ReceiptEventBalanceDebited   = "balance_debited"
	ReceiptEventDepositUpdated   = "deposit_updated"
	ReceiptEventUpdated          = "updated"
	ReceiptEventImageRegenerated = "image_regenerated"
)

var (
	ReceiptSortAllow = map[string]struct{}{
		"created_at":         {},
		"service_date":       {},
		"final_amount_cents": {},
		"customer_name":      {},
		"playmate_name":      {},
	}
	AdminReceiptSortAllow = map[string]struct{}{
		"created_at":         {},
		"service_date":       {},
		"final_amount_cents": {},
		"customer_name":      {},
		"playmate_name":      {},
	}
	PlaymateSortAllow = map[string]struct{}{
		"display_name": {},
	}
	CashierSortAllow = map[string]struct{}{
		"display_name": {},
	}
	TeamSortAllow = map[string]struct{}{
		"team_name": {},
	}
	CustomerSortAllow = map[string]struct{}{
		"display_name": {},
	}
	CustomerTopUpSortAllow = map[string]struct{}{
		"created_at": {},
	}
	CustomerTopUpAdminSortAllow = map[string]struct{}{
		"created_at":    {},
		"amount_cents":  {},
		"customer_name": {},
	}
	AdminUserSortAllow = map[string]struct{}{
		"created_at":   {},
		"username":     {},
		"display_name": {},
		"role":         {},
		"status":       {},
	}
)
