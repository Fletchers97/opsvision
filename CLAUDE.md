# CLAUDE.md — OpsVision Working Instructions

## First read

Before making changes, read:

1. `README.md`
2. `PRODUCT_REQUIREMENTS.md`
3. `docs/domain/DOMAIN_MODEL.md`
4. `docs/architecture/SYSTEM_ARCHITECTURE.md`
5. `PROJECT_STATUS.md`
6. Relevant ADRs in `docs/decisions/`

Inspect the current source code and Git status before editing.

## Product and architecture guardrails

- OpsVision is an industrial asset monitoring portfolio project, not a certified safety or industrial-control system.
- The first MVP use case is a vertical cylindrical liquid storage tank and a simulated top-mounted radar level transmitter.
- The backend starts as a Go modular monolith. Do not introduce microservices without an explicit, documented reason.
- The simulator is a separate Go executable. It must not expose its hidden simulated true tank volume to the backend; the backend must derive state from the simulated sensor measurement and persisted configuration.
- MVP telemetry transport is HTTP + JSON. MQTT, Protobuf, Kafka, Kubernetes, and cloud deployment are not default requirements; propose them only when a concrete need is established.
- PostgreSQL is the planned backend database. SQLite persistent outbox for the simulator is still a proposal until formally accepted.
- The first local prototype has one operator and no authentication. Authentication/authorization is required before public deployment of protected data or administrative functionality.
- Preserve the distinctions between Tank operational status, Sensor lifecycle, Sensor connectivity, and Measurement quality.
- Preserve raw readings and validation outcomes when an event can be attributed to a known installation. Invalid or suspect readings must not silently replace confirmed current state.
- `event_id` is the idempotency identity. `sequence_number` orders readings within one SensorInstallation; do not conflate their responsibilities.
- Distinguish `measured_at` from `received_at`. Replayed historical messages must not refresh live connectivity or roll back current state.

## Engineering practices

- Prefer small, focused, reviewable changes.
- Explain the intended change and affected modules before broad or architectural edits.
- Do not silently change accepted architecture, public contracts, or domain invariants. Raise conflicts and ask for a decision.
- Label decisions as Accepted, Proposed, or Open. Do not convert a proposal into an accepted decision without approval.
- Keep domain logic independent of HTTP, PostgreSQL, filesystem, and cloud SDKs.
- Keep application use cases responsible for orchestration; infrastructure implements persistence and external-system adapters.
- Avoid premature abstractions and speculative frameworks.
- Use standard library solutions unless a dependency has a clear benefit.
- Add tests for business rules and edge cases. Do not claim a test passed unless it was run.
- Run `gofmt` on changed Go files and `go test ./...` from `backend/`.
- Do not change generated, vendored, or unrelated files without a reason.

## Documentation discipline

At the end of a task:

1. Summarize files changed and why.
2. Record tests/commands actually run and their result.
3. Update `PROJECT_STATUS.md`.
4. Update `SYSTEM_ARCHITECTURE.md`, `DOMAIN_MODEL.md`, or an ADR if an accepted decision changed.
5. Keep unresolved questions visible.

`PRODUCT_REQUIREMENTS.md` describes what/why. `DOMAIN_MODEL.md` describes domain concepts and invariants. `SYSTEM_ARCHITECTURE.md` describes technical components and boundaries. ADRs record significant decisions and consequences. `PROJECT_STATUS.md` records progress and next steps.
