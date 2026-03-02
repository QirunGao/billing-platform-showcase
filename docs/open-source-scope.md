# Open-Source Scope Plan

This document records the selective open-source extraction strategy.

## Whitelist (copied as-is)
- `.gitignore`
- `internal/config/internal_constants.go`
- `internal/domain/receipts/calc.go`
- `internal/domain/receipts/receipt.go`
- `internal/domain/receipts/date.go`
- `internal/domain/receipts/deposit.go`
- `contracts/errors.md`
- `contracts/data_types.md`

## Greylist (copied then modified)
- `README.md`: replaced with open-source focused introduction
- `config.template`: removed production/infrastructure secrets and private endpoints
- `go.mod`: changed module name and reduced dependencies to showcase minimum
- `contracts/openapi.yaml`: replaced with minimal public demo contract

## Blacklist (excluded)
- `internal/repo/**`
- `internal/infra/**`
- `internal/background/**`
- `sql/**`
- `deploy/**`
- `dist/**`
- private module path and production runtime wiring

## Mock strategy
- Added `internal/mock` in-memory quote repository.
- Added `internal/app` service that depends on `internal/ports` only.
- Added `internal/api` handlers exposing demo endpoints.
- `cmd/server` now wires mock dependencies to keep the project runnable without private systems.
