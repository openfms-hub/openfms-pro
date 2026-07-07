# Legacy AI Milestones Archive

This directory preserves the M0-M5 AI-generated milestone documents from the early OpenFMS MVP build.

These files are historical records only. They predate the target data model migration and contain old assumptions such as:

- Fleet-only product framing
- Old MVP tables such as `vehicles`, `fleets`, `telemetry`, `users`, and `user_roles`
- Old repository naming such as `openfms-hub/open-fms`
- Earlier test counts and milestone status that have since changed

The current source of truth is:

- [Project Charter](../../../charter.md)
- [Documentation Index](../../README.md)
- [Data Model Blueprint v1](../../data-model-blueprint-v1.md)
- [Target Model Runtime Closure v1](../../target-model-runtime-closure-v1.md)
- [Product Runtime v1 Implementation Plan](../../superpowers/plans/2026-07-07-product-runtime-v1.md)

---

## Archived Dispatch Briefs

| File | Original purpose |
|---|---|
| `dispatch/m0-dispatch-brief.md` | Architecture, protocol abstraction, repository initialization |
| `dispatch/m1-dispatch-brief.md` | Protocol gateway, codecs, simulator |
| `dispatch/m2-dispatch-brief.md` | Backend service and old MVP data layer |
| `dispatch/m3-dispatch-brief.md` | Web frontend base features |
| `dispatch/m4-dispatch-brief.md` | Docker Compose MVP integration |
| `dispatch/m5-dispatch-brief.md` | Web frontend tests and E2E coverage |

## Archived Completion Reports

| File | Original purpose |
|---|---|
| `completion/m0-completion-report.md` | M0 completion summary |
| `completion/m1-completion-report.md` | M1 completion summary |
| `completion/m2-completion-report.md` | M2 completion summary |
| `completion/m3-completion-report.md` | M3 completion summary |
| `completion/m4-completion-report.md` | M4 completion summary |
| `completion/m5-completion-report.md` | M5 completion summary |

---

## Retention Policy

Keep these documents until the project has a stable changelog and release notes process. Do not use archived documents to guide new feature implementation unless the active docs explicitly refer to them.
