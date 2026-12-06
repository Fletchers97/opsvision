# OpsVision — System Architecture

**Document ID:** SA-001  
**Version:** 0.1 (Initial Draft)  
**Status:** Draft — boundaries and implementation details require review  
**Last updated:** 2026-12-05

## 1. Purpose

Describe the technical structure of OpsVision: runtime components, responsibilities, communication paths, deployment direction, and important quality attributes. This document complements (but does not replace) `PRODUCT_REQUIREMENTS.md` and `docs/domain/DOMAIN_MODEL.md`.

## 2. Architecture goals

- Keep the first end-to-end system understandable and testable.
- Maintain clear boundaries between transport, application orchestration, domain rules, and infrastructure adapters.
- Preserve raw telemetry, idempotency, event ordering, and current-state correctness.
- Keep the simulator replaceable by real device/gateway integrations in a future version.
- Avoid premature microservices and infrastructure complexity.

## 3. Runtime components (initial direction)

| Component | Responsibility | Initial technology | Status |
|---|---|---|---|
| Device Simulator | Models tank behaviour and radar output; sends telemetry | Go | Planned separate executable |
| Backend API | Ingests telemetry, executes use cases, exposes dashboard API | Go modular monolith | Accepted direction |
| Persistence | Stores tanks, installations, measurements, alerts | PostgreSQL | Planned |
| Web Dashboard | Displays current state, history, and alerts | React + TypeScript | Planned |
| Simulator Outbox | Persists undelivered simulator events for retry | SQLite | Proposed; detailed design pending |

## 4. Context view

```mermaid
flowchart LR
    OP["Operator"] --> UI["OpsVision Web Dashboard"]
    UI <-->|"HTTPS / REST API"| API["OpsVision Backend"]
    SIM["Go Device Simulator<br/>(development/demo) "] -->|"HTTP + JSON telemetry"| API
    HW["Future physical sensors / gateway"] -. "Future integration" .-> API
    API <--> DB[("PostgreSQL")]
```

The simulator is a development/demo source of telemetry. In a future physical deployment, an appropriate device gateway or integration adapter would supply telemetry. Real industrial protocols and device compatibility are explicitly outside the initial MVP.

## 5. Backend logical layers (initial direction)

```mermaid
flowchart TB
    T["Transport layer<br/>HTTP handlers / JSON DTOs"] --> A["Application layer<br/>Use cases / orchestration"]
    A --> D["Domain layer<br/>Entities / value objects / rules"]
    A --> P["Ports / repository interfaces"]
    I["Infrastructure layer<br/>PostgreSQL adapters / migrations"] -. "implements ports" .-> P
    I --> DB[("PostgreSQL")]
```

The application layer orchestrates a use case; it does not contain SQL or HTTP concerns. The domain layer contains business rules such as radar-distance interpretation, tank geometry calculations, validation, and alert rules. Infrastructure provides database and external-system implementations for interfaces owned by inner layers. Exact Go package boundaries will be refined through code and tests.

## 6. Telemetry ingestion flow (initial direction)

1. Receive an HTTP/JSON envelope.
2. Parse and validate the transport envelope.
3. Associate it with a known SensorInstallation.
4. Check `event_id` idempotency and `(installation_id, sequence_number)` uniqueness.
5. Record fresh live contact separately from domain measurement quality, subject to timestamp sanity checks.
6. Preserve the raw reading once it can be attributed to a known installation.
7. Apply domain validation and calculate derived values where possible.
8. Persist the measurement and related state/alert changes transactionally as required.
9. Advance confirmed current state only from an eligible, valid, newer measurement for the active installation.
10. Acknowledge delivery only after the durable database transaction commits; acknowledge a verified duplicate idempotently.

Exact transaction boundaries, response codes, conflict semantics, retry/backoff, and outbox schema remain for detailed design.

## 7. Local development topology (planned)

Initially, developers will run the backend, simulator, PostgreSQL, and frontend locally. Docker Compose may be introduced once PostgreSQL and multiple processes are required. Cloud hosting is a later milestone, not a prerequisite for domain development.

## 8. Quality and reliability considerations

- Idempotent event ingestion.
- Separate source event time (`measured_at`) and backend receipt time (`received_at`).
- Preserve delayed readings without rolling back the current state.
- Separate Sensor lifecycle, connectivity, and Measurement quality.
- Keep historical measurements immutable/append-oriented.
- Show stale/offline freshness honestly in the dashboard.
- Bound simulator outbox storage and define behaviour when storage limits are reached.
- Add automated unit, integration, and end-to-end tests as components are introduced.

## 9. Decisions and open questions

### Accepted direction

- Go modular monolith for the backend.
- Separate Go simulator executable.
- HTTP + JSON for MVP telemetry.
- PostgreSQL as planned backend persistence.
- React + TypeScript dashboard.

### Proposed / open

- SQLite persistent outbox for simulator delivery.
- Exact package boundaries and dependency injection approach.
- Whether to use a dedicated persisted `CurrentTankState` table or a query projection in the MVP.
- API response/error contract and batch-ingestion semantics.
- Exact sensor freshness/heartbeat semantics for future real devices.
- Transaction and alert persistence boundaries.
- Docker Compose topology and later AWS deployment design.

## 10. Related documents

- `PRODUCT_REQUIREMENTS.md`
- `docs/domain/DOMAIN_MODEL.md`
- `PROJECT_STATUS.md`
- `CLAUDE.md`
- `docs/decisions/`
