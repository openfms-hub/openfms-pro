# Contributing to OpenFMS

Thank you for contributing to OpenFMS. This repository is currently a Docker-runnable MVP/demo that has been migrated to the target IoT asset data model.

The current source of truth for implementation direction is:

- [Project Charter](charter.md)
- [Documentation Index](docs/README.md)
- [Current Release Plans and Status](docs/releases/README.md)
- [Agent Instructions](AGENTS.md)
- [Engineering Collaboration Guidelines](docs/engineering-collaboration-guidelines.md)

---

## Quick Start

```bash
git clone https://github.com/openfms-hub/openfms-pro.git
cd openfms-pro
docker compose -f deploy/docker-compose.yml --profile demo up --build -d
```

Open http://localhost and log in with:

```text
admin / admin123
```

See [docs/dev-environment.md](docs/dev-environment.md) for detailed setup.

---

## Current Development Baseline

- The old MVP tables have been removed by `000019_drop_legacy_mvp_tables`.
- New work should use the target model: `assets`, `organizations`, `devices`, `device_identities`, `device_components`, `asset_device_bindings`, `telemetry_observations`, `events`, and `alerts`.
- Compatibility endpoints such as `/vehicles` and `/fleets` may remain for P0 runtime, but new backend behavior should be implemented against the target model.
- Every repository query that reads or writes tenant data must apply explicit tenant scoping.

---

## Code Standards

### Go

- Prefer existing repository, handler, and service patterns.
- Keep tenant filtering explicit.
- Use `context.Context` in repository/service methods.
- Use structured errors and existing response helpers.
- Run Go tests before committing:

```bash
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc './scripts/test-go.sh'
```

### Frontend

- Use TypeScript types from `web/src/types/index.ts`.
- API access should go through typed helpers in `web/src/api/client.ts`.
- Keep UI consistent with the current operational dashboard style.
- Add or update Vitest tests for changed pages, hooks, or API helpers.

```bash
cd web
npm run test:unit
npm run build
```

### E2E

Add Playwright coverage for new user-facing flows:

```bash
cd web
npm run test:e2e
```

---

## Commit Workflow

Use focused commits and conventional commit messages:

```text
feat: add asset detail API
fix: enforce tenant scope in telemetry query
docs: update product runtime status
test: cover unknown device claim flow
```

For the current collaboration workflow:

- Complete one task at a time.
- Run the relevant verification commands before committing.
- Commit locally after each task.
- Push only after the user confirms.

---

## Documentation

When changing behavior, update the closest active document:

- API behavior: `docs/api-contract-v1.md`
- Data model behavior: `docs/data-model-*.md`
- Runtime plans and status: `docs/releases/vX.YY/plan.md` and `status.md`
- Testing commands: `docs/testing.md`
- Development setup: `docs/dev-environment.md`

Historical M0-M5 AI-generated milestone documents are archived under `docs/archive/legacy-ai-milestones/` and are not the current source of truth.

---

## License

By contributing, you agree that your contributions are licensed under Apache 2.0.
