# Chaos Runner (Go) — Feature Blueprint

This document outlines the target capabilities for a Kubernetes chaos runner inspired by projects like Chaos Mesh and Pumba, implemented fully in Go.

## 1) Core Goals

- Validate cluster and service resilience under controlled fault injection.
- Provide repeatable, auditable, and safe chaos experiments.
- Work as a standalone runner and as a Kubernetes-native controller/operator.
- Keep blast radius explicit and bounded by default.

## 2) Experiment Model

- **Experiment CRD / Spec (YAML + Go structs)**
  - `metadata`: name, namespace, labels, owner.
  - `target`: namespace selector, label selector, pod selector, node selector.
  - `fault`: one or more fault actions (network, pod, node, disk, etc.).
  - `schedule`: once, fixed interval, cron, duration.
  - `safety`: max affected %, max concurrent disruptions, kill switch.
  - `rollback`: auto-heal strategy and timeout.
- **Composable faults**
  - Sequential and parallel execution blocks.
  - Weighted random selection from eligible targets.
- **Reusable templates**
  - Parameterized experiment templates and team presets.

## 3) Fault Types to Support

### Pod / Workload Level

- Pod kill (graceful and forced).
- Container kill / restart.
- CPU stress (quota throttling or stress workload).
- Memory stress / memory pressure.
- I/O stress (read/write load, fsync latency).
- Process pause/resume (SIGSTOP/SIGCONT style behavior).
- Ephemeral storage fill.

### Network Level

- Packet delay (latency injection).
- Packet loss / corruption / duplication.
- Bandwidth throttling and rate limiting.
- DNS fault injection (NXDOMAIN, latency, wrong answers in test scope).
- Traffic blackhole / partition between selected services/namespaces.
- Egress / ingress drops by protocol/port.

### Node Level

- Node drain / cordon simulation.
- Kubelet outage simulation.
- Node network partition.
- Disk pressure simulation.
- CPU hog on node.
- Time skew (if safe/allowed in env).

### Kubernetes Control Plane / API Behavior

- API server latency/failure simulation at client side (proxy mode).
- Admission webhook timeout/failure simulation.
- Etcd dependency latency simulation (via proxy layer, when available).

### Cloud / Infra Dependency Faults

- Object store/API dependency latency/errors.
- Message queue and database dependency outage simulation.
- External endpoint failures via sidecar/proxy injection.

## 4) Safety, Guardrails, and Governance

- Default dry-run mode with impact preview.
- Blast radius policies:
  - Max pods/nodes affected.
  - Namespace deny/allow lists.
  - Critical workload protection labels.
- Time-bounded chaos (mandatory timeout).
- Global emergency stop (CLI + CRD flag).
- Auto-rollback on SLO breach (optional integration).
- Approval gates for production namespaces.
- RBAC-scoped execution and least-privilege service accounts.

## 5) Observability & Verification

- Built-in probes before, during, after chaos:
  - HTTP/gRPC health probes.
  - Kubernetes resource state probes.
  - Custom command probes.
- Metrics export (Prometheus):
  - Active experiments, success/failure, rollback count.
  - Fault duration, impacted targets, error categories.
- Structured logs and event stream.
- OpenTelemetry traces for experiment lifecycle.
- Optional SLO assertions and pass/fail verdict.

## 6) Scheduling & Orchestration

- One-shot execution.
- Recurring schedules (cron-like).
- Campaign mode (multi-step scenarios over time).
- Dependency graph between stages.
- Concurrency controls per cluster/namespace/team.

## 7) Execution Architecture (Go)

- **Controller/Operator mode** (Kubernetes):
  - Built with `controller-runtime`.
  - Reconcile loop for `ChaosExperiment` and `ChaosCampaign` CRDs.
- **Agent/Daemon mode** (optional per-node):
  - Privileged operations for tc/netem, cgroups, nsenter where needed.
- **CLI mode**:
  - Local and in-cluster execution.
  - `plan`, `run`, `pause`, `resume`, `abort`, `report` commands.
- **Plugin interface**:
  - Go interfaces for new fault providers.
  - Versioned plugin contracts.

## 8) API & UX

- Kubernetes-native CRDs + status conditions.
- Go SDK for programmatic experiment creation.
- REST/gRPC API for external systems.
- CLI with rich output and JSON mode.
- Web dashboard (future) for campaigns, status, and reports.

## 9) Reporting & Audit

- Immutable experiment run records.
- Per-run timeline with target list and actions.
- Exportable reports (JSON/Markdown).
- Audit metadata: actor, source, approval, policy checks.

## 10) Security Requirements

- Signed experiment specs (optional).
- Admission validation for unsafe configs.
- Secret-safe logging (redaction).
- Namespace and workload tenancy isolation.
- Image provenance and SBOM for runner components.

## 11) Extensibility Roadmap

- Service mesh-aware faults (Istio/Linkerd traffic rules).
- Stateful system patterns (Kafka, Redis, Postgres scenario packs).
- Multi-cluster orchestration and federation.
- GameDays and CI integration profiles.
- Fault recommendation engine from production incidents.

## 12) MVP Cut (Suggested)

For a strong first release in Go, prioritize:

1. CRD-backed experiments (pod kill, network delay/loss, CPU/memory stress).
2. Safety controls (blast radius, timeout, dry-run, emergency stop).
3. Scheduler (one-shot + cron).
4. Prometheus metrics + structured logs + status conditions.
5. CLI + basic report output.

## 13) Nice-to-Have Early

- Campaigns (multi-step orchestration).
- SLO-based automated rollback.
- Dependency fault injection via sidecar/proxy.
- Reusable templates library.

---

If you want, next I can convert this into:

- concrete Go package layout,
- CRD schemas (`v1alpha1`),
- and an implementation plan with milestones (MVP -> v1).
