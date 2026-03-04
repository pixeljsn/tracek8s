# Chaos Runner Go Implementation Plan

This plan turns the feature blueprint into deliverable milestones.

## Milestone 0 — Foundations

- Initialize Go module and API package layout.
- Define `ChaosExperiment` API types (`v1alpha1`) for target/fault/safety/schedule/status.
- Add validation strategy (enum checks, required fields, timeouts).

### Testing approach

- Add table-driven unit tests for spec validation (required fields, enum constraints, timeout bounds).
- Add serialization round-trip tests (YAML/JSON -> Go structs -> YAML/JSON) for API compatibility.
- Add lint + static analysis checks (`go test`, `go vet`, `staticcheck`) in CI.

## Milestone 1 — MVP Controller + Runner

- Build `controller-runtime` reconciliation loop for `ChaosExperiment`.
- Implement one-shot runs with timeout enforcement.
- Implement first fault handlers:
  - `PodKill`
  - `NetworkDelay`
  - `NetworkLoss`
  - `CPUStress`
  - `MemoryStress`
- Add dry-run action planner and event recording.

### Testing approach

- Unit test reconciler transitions (Pending -> Running -> Completed/Failed) using controller-runtime fake client.
- Unit test planner output for dry-run mode and blast-radius estimation.
- Add integration tests with envtest for CRD reconciliation and status updates.
- Add fault-handler contract tests with mocked executors to verify action generation and timeout behavior.

## Milestone 2 — Safety & Governance

- Enforce blast radius limits.
- Honor protected namespaces and critical-workload labels.
- Add global emergency stop handling.
- Integrate RBAC-scoped service account model.

### Testing approach

- Add policy unit tests for allow/deny namespace filtering and protected label bypass prevention.
- Add negative integration tests proving unsafe experiments are rejected before execution.
- Add RBAC tests (service-account scoped) to ensure least-privilege behavior in-cluster.
- Add emergency-stop tests that assert immediate halt + status condition/event emission.

## Milestone 3 — Scheduling + Reporting

- Add interval + cron scheduling.
- Produce experiment run summaries (JSON + Markdown).
- Export Prometheus metrics:
  - active runs
  - pass/fail
  - rollback count
  - fault duration

### Testing approach

- Add schedule parser tests for cron/interval edge cases (DST, overlap windows, invalid expressions).
- Add deterministic clock-based tests for next-run calculations.
- Add metrics assertions via Prometheus test registry for counters/gauges/histograms.
- Add golden-file tests for JSON/Markdown report output structure.

## Milestone 4 — Operator Hardening

- Add retries and idempotent reconcile behavior.
- Add condition-driven status transitions.
- Add OpenTelemetry spans for lifecycle phases.
- Add e2e tests with kind.

### Testing approach

- Add chaos-on-chaos resiliency tests: controller restarts during active experiments, reconcile resume checks.
- Add idempotency tests to confirm duplicate reconcile events do not duplicate disruptions.
- Add tracing tests validating required span names/attributes for each lifecycle stage.
- Add end-to-end kind suite covering happy-path, failure injection, rollback, and emergency-stop recovery.

## Initial Go Package Layout

```text
cmd/
  controller/
  cli/
api/
  v1alpha1/
internal/
  controller/
  planner/
  executor/
  faults/
    podkill/
    network/
    stress/
  safety/
  metrics/
  report/
```

## Definition of Done for MVP

- Experiment CRD spec accepted and validated.
- One-shot experiment execution works in-cluster.
- Safety checks block invalid runs.
- Metrics and status conditions reflect lifecycle.
- CLI can submit/list/abort experiments.
- CI includes unit + integration tests with coverage gates for API validation, controller flow, and safety checks.
