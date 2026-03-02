## Billing Platform Showcase (Selective Open Source)

This repository is a selective open-source showcase extracted from a private billing platform.
It demonstrates architecture and engineering practices while removing core commercial logic.

### What is included
- Layered architecture skeleton (`api -> app -> domain -> ports`)
- Domain-level validation and amount calculation examples
- Error model and consistent HTTP error envelope
- Mock repository to run the project without private infrastructure
- Minimal OpenAPI contract for demo endpoints

### What is intentionally removed
- Core settlement workflows and private business decision logic
- Production database access layer and SQL files
- Background jobs tied to private operations
- Deployment assets and internal environment details

### Quick start

```bash
go mod tidy
go run ./cmd/server
```

Default address: `:8081`

### Demo endpoints
- `GET /healthz`
- `POST /api/v1/quotes/preview`

See `contracts/openapi.yaml` for details.

### Open-source scope
See `docs/open-source-scope.md` for whitelist/greylist/blacklist and mock strategy.
