# Errors

This file describes public error codes and suggested HTTP status mapping. Implementations can map `internal/ports` errors (ErrNotFound/ErrConflict/ErrValidation/ErrEditNotAllowed/ErrUnavailable/ErrRetryable) to stable `error.code` values.

## Response Envelope
Failure response:
```json
{
  "request_id": "uuid",
  "trace_id": "trace-id",
  "error": {
    "code": "validation.invalid_argument",
    "message": "human readable",
    "details": {"field": "reason"}
  }
}
```

## Error Code Map

Error codes use a `<domain>.<error>` naming convention for specificity.

### Auth (401/403)
- `auth.unauthorized` -> 401: missing or invalid authentication
- `auth.forbidden` -> 403: authenticated but not permitted
- `auth.invalid_credentials` -> 401: invalid username or password
- `auth.refresh_invalid` -> 401: refresh token invalid or expired

### Validation (400)
- `validation.invalid_argument` -> 400
  - includes: JSON parse errors, invalid field formats (including invalid Idempotency-Key format), range/mutual-exclusion violations, invalid pagination/sort params, missing required filter parameters.
  - when Idempotency-Key format is invalid, `details` includes `"Idempotency-Key"`.
- `idempotency.key_required` -> 400: Idempotency-Key header missing

### Not Found (404)
- `receipt.not_found` -> 404: receipt not found
- `customer.not_found` -> 404: customer not found
- `top_up.not_found` -> 404: top-up not found
- `user.not_found` -> 404: user not found
- `playmate.not_found` -> 404: playmate not found
- `payroll.run_not_found` -> 404: payroll run not found

### Conflict (409)
- `idempotency.conflict` -> 409: idempotency key already used with different request
- `balance.insufficient` -> 409: attempted to settle via customer balance with insufficient funds
- `receipt.edit_not_allowed` -> 409: receipt already settled and cannot be edited
- `receipt.image_not_ready` -> 409: receipt image not yet generated
- `playmate.not_active` -> 409: playmate is not active

### Forbidden (403)
- `receipt.forbidden` -> 403: not allowed to access this receipt

### Server Errors (500/503)
- `internal.db` -> 500: database error
- `internal.unexpected` -> 500: uncategorized internal error
- `internal.misconfig` -> 500: missing critical configuration
- `internal.render_failed` -> 500: receipt image rendering failed

## details
- `details` keys should use `json dot-path` (e.g., `form.playmate_id`).
- **Do not** pass repo `keyCtx` (such as `op=...`) directly to clients; log it for investigation instead.
