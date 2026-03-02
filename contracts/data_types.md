# Data Types & Global Conventions

## IDs
- Every outward-facing ID is a UUID string; clients should treat it as opaque. Internally we generate most IDs (payroll run, receipt event, refresh token, etc.) using **UUIDv7** so the timestamps remain sortable.

## Time & Date
- Timestamp fields (e.g., `created_at`) follow RFC3339.
- `service_date` carries a plain `YYYY-MM-DD` date in UTC (time-of-day is always 00:00:00).

## Money
- Money fields consistently use `*_amount_cents` (int64) to represent currency in cents.
- `balance_cents` follows the same convention and is always non-negative.
- `balance_cents` belongs to **customers** only (users/admins/cashiers/playmates do not carry balances).

## Receipt classification & settlement
- `settlement_method`: `cash` or `balance` (balance deducts from `customer.balance_cents`).
- `category`: `normal`, `gift`, `deposit`.
- `top_up` receipts no longer exist; balance additions use the customer top-up APIs and have their own audit records.
- Deposit receipts carry:
  - `deposit_expires_on` in `YYYY-MM-DD` (required).
  - `deposit_valid` (bool) indicates whether the deposit is still valid by date; it is derived from `deposit_expires_on` and the current date.
  - `deposit_used` (bool) indicates the deposit has already been consumed.
  - `deposit_expired`: computed by comparing `deposit_expires_on` with the current date (clients can derive from the expiry timestamp).
- `playmate_ids`: non-empty list of UUIDv7 strings; duplicates are rejected. Every listed playmate must be `active`.
- `customer_id`: UUIDv7 string referencing an existing customer.

## Option[T]
`internal/ports.Option[T]` indicates an optional/absent value.
- `Valid=false` means the field is absent.
- For pointer-like structures (maps, slices, byte arrays) the `Value` must be a **non-nil empty value** when `Valid=false` (e.g., `make([]byte, 0)`).

## Pagination
- Common pagination parameters exist on every list endpoint.
- `page` is optional; when omitted, default is 1.
- `page_size` is optional; when omitted, default is 20. It is capped at 200.

## Sorting
- `sort=field` means ascending, `sort=-field` means descending.
- The repo still maintains a whitelist for each endpoint (SQL injection protection), so the acceptable sort fields are part of the strong contract.

## Filters & normalization
- List endpoint filters are optional query parameters. Clients may omit them for "no filter".
- Enum filters such as `role`, `status`, and `settled` are validated and normalized at the API layer (`internal/api/params.go`) so the repo only sees canonical text/option values. Empty or whitespace-only filters are rejected.
- Pagination defaults (`page=1`, `page_size=20`) and bounds (`page_size` capped at 200) also live at the API level; the repo trusts that callers followed the contract.
- For JSON request bodies, optional fields may be omitted (the body may be empty). Missing keys are treated as absent.

## Empty values
- Empty strings are invalid for all fields **except** `notes` (which allows empty string to mean "no notes").
- Empty arrays/maps are always invalid. Clients must omit optional fields to express "empty".
- The API does not coerce empty values. If a field is present, it must be non-empty and valid (except `notes`).

## Enums & statuses
- `role` must be one of the values defined in `internal/ports/constants.go` (`admin`, `cashier`, `playmate`). The app/service layer (`internal/app/auth_service.go`) enforces this and rejects invalid payloads.
- `status` has two values: `active` and `disabled`. The service layer normalizes them during creation/update and treats `disabled` as the only way to delete a user.
- `ReceiptImageStatus` (`none`, `generating`, `ready`, `failed`) and `PayrollRunStatus` (`computed`, `finalized`) are also defined in `internal/ports/constants.go`; the domain/service layers orchestrate state transitions while the repo persists the chosen values.
