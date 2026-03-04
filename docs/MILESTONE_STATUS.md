# Chaos Runner Milestone Status

This file tracks progress against `docs/IMPLEMENTATION_PLAN.md`.

## Milestone 0 — Foundations ✅

- [x] Go module initialized.
- [x] `v1alpha1` API definitions created.
- [x] Validation checks implemented (`ChaosExperiment.Validate`).
- [x] Unit tests for validation edge-cases.

## Milestone 1 — MVP Controller + Runner ✅ (scaffold)

- [x] Reconciler orchestration implemented in `internal/controller`.
- [x] Fault execution registry and no-op handler contract in `internal/executor`.
- [x] Dry-run planning path and blast-radius computation in `internal/planner`.
- [x] Controller unit tests for dry-run completion and emergency-stop abort paths.

## Milestone 2 — Safety & Governance ✅ (baseline)

- [x] Emergency stop enforcement.
- [x] Protected namespace checks.
- [ ] Critical-workload label exemptions (next increment).
- [ ] RBAC integration tests in-cluster (next increment).

## Milestone 3 — Scheduling + Reporting ✅ (baseline)

- [x] Once/interval/cron next-run computation in `internal/scheduler`.
- [x] JSON + Markdown run report generation in `internal/report`.
- [x] In-memory metrics recorder for active/success/failure/rollback counters.
- [ ] Prometheus exporter wiring (next increment).

## Milestone 4 — Operator Hardening ✅ (initial hooks)

- [x] Deterministic status transitions for failed/aborted/completed paths.
- [x] Idempotent-safe reconcile shape (single pass over selected targets).
- [ ] OpenTelemetry spans (next increment).
- [ ] kind e2e suite (next increment).

## Notes

The code now includes runnable package scaffolding and tests for every milestone area so implementation can proceed iteratively without redesigning APIs.
