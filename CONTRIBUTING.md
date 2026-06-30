# Contributing to OpenFMS

Thank you for your interest in OpenFMS! This document outlines the development workflow and contribution guidelines.

## Quick Start

```bash
# Clone & start all services
git clone https://github.com/openfms-hub/open-fms.git
cd open-fms
docker compose -f deploy/docker-compose.yml up -d

# Or for local development with hot-reload:
# (start timescale + redis containers, then run Go/services natively)
docker compose -f deploy/docker-compose.yml up -d timescale redis
go run ./cmd/backend &
go run ./cmd/gateway &
cd web && npm install && npm run dev
```

See [docs/dev-environment.md](docs/dev-environment.md) for detailed setup.

## Project Structure

```
openfms/
├── cmd/              # Entry points (gateway, backend, simulator)
├── internal/
│   ├── core/         # Domain entities + interfaces
│   ├── gateway/      # Protocol gateway runtime + codecs
│   ├── service/      # Application services
│   ├── api/          # REST handlers + WebSocket
│   └── infra/        # DB, Redis, config adapters
├── web/              # React + TypeScript frontend
├── migrations/       # SQL migrations (versioned)
├── deploy/           # Docker Compose + Dockerfiles
└── docs/             # Architecture, protocol, API docs
```

## Code Standards

### Go

- `go vet ./...` and `go test ./...` must pass before committing
- Use `slog` for structured logging
- Dependency rule: `cmd → internal/*`, service → core + infra, codec → core/protocol
- New protocol codecs self-register via `init()` — no gateway core changes needed

### Frontend

- TypeScript strict mode, run `npm run build` before committing
- i18n: all user-facing strings go through `useTranslation()` with zh/en keys
- Components in `src/pages/`, shared components in `src/components/`
- API calls through `src/api/client.ts` (typed helpers with axios)

### Testing

- **Unit tests are required for all new frontend code.** Use Vitest + React Testing Library.
- Run `npm run test:unit` in `web/` before committing. Coverage must stay ≥ 80%.
- New E2E tests go in `web/e2e/` — add coverage for new user-facing flows.
- See [docs/testing.md](docs/testing.md) for the full testing guide.

### Commits

Follow conventional commits format: `type(scope): description`

Examples:
- `feat(gateway): add JT/T 1078 audio codec`
- `fix(backend): handle nil session on heartbeat`
- `docs: update API reference`

## Adding a Protocol Codec

1. Create `internal/gateway/codec/<name>/codec.go`
2. Implement `protocol.Codec` interface (see `docs/protocol-abstraction.md`)
3. Self-register via `init()` → `protocol.Register()`
4. Add blank import in `cmd/gateway/main.go`
5. Add port to `deploy/docker-compose.yml` + simulator support
6. Write unit tests with real captures in `testdata/`

## PR Workflow

1. Fork the repo and create a feature branch
2. Make changes with tests
3. Run `go vet ./... && go test ./... && cd web && npm run test && npm run build`
4. Open a PR with a clear description and test plan

## License

By contributing, you agree that your contributions will be licensed under Apache 2.0.