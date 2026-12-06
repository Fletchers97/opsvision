# OpsVision — Project Status

**Last updated:** 2026-12-06  
**Overall status:** Active — foundation and first domain-code slice  
**Current phase:** Phase 1 — architecture foundations / first implementation

## Project objective

Build a credible, demonstrable industrial asset monitoring platform that showcases strong Go backend engineering and sound software design. The first use case is monitoring a simulated vertical cylindrical liquid storage tank with a radar-style level measurement.

## Completed decisions

- [x] Product direction: industry-adaptable platform; first use case is liquid storage tanks.
- [x] MVP tank geometry: vertical cylinder with flat bottom and constant cross-section.
- [x] Simulated radar output: distance from measurement reference point to liquid surface in millimetres.
- [x] Backend derives liquid height, fill percentage, and volume from measurement plus Tank/Installation configuration.
- [x] Tank operational status is independent of Sensor lifecycle and connectivity.
- [x] Sensor lifecycle and connectivity are separate; measurement quality is separate from both.
- [x] Measurement history is retained; older events must not roll back current state.
- [x] Duplicate delivery is handled idempotently using `event_id`; `sequence_number` orders events within an installation.
- [x] Invalid and suspect readings are preserved when they can be associated with a known installation; they do not silently overwrite the last confirmed state.
- [x] Alerts represent condition episodes; acknowledgement and resolution are separate.
- [x] Initial telemetry transport direction: HTTP + JSON.
- [x] Backend direction: Go modular monolith.
- [x] Initial simulator direction: separate Go executable, configured by a local configuration file.
- [x] First local prototype has one operator and no login; authentication is required before a protected public deployment.

## Documents present

- `PRODUCT_REQUIREMENTS.md` — v1.4 reviewed draft.
- `docs/domain/DOMAIN_MODEL.md` — v0.4 consolidated review draft.
- `docs/architecture/SYSTEM_ARCHITECTURE.md` — initial architecture draft.
- `CLAUDE.md` — AI collaboration and repository instructions.

## Current code

- [x] Go module initialized under `backend/`.
- [x] Vertical cylinder geometry calculations implemented with unit tests.
- [x] Radar distance-to-liquid-height calculation implemented with unit tests.
- [x] In the preparation environment (Go 1.23.2), `go test ./... -cover`, `go vet ./...`, and `go test -race ./...` pass for the current domain packages. Statement coverage is 100% within those two small packages; this is not overall project coverage.
- [ ] Run the same checks on the developer's Windows machine after extracting the archive.
- [ ] HTTP telemetry endpoint.
- [ ] PostgreSQL repository and migrations.
- [ ] Device Simulator and persistent outbox.
- [ ] React dashboard.

## Open design items

- Final Tank/SensorInstallation/Measurement relational schema and constraints.
- Exact `SUSPECT` confirmation and recovery policy.
- Alert grouping, recovery thresholds, and hysteresis values.
- Simulator configuration format and scenario schema.
- Persistent simulator outbox design (SQLite is proposed, not yet accepted as final).
- API request/response and error contract.
- Whether CurrentTankState remains a query projection or becomes a persisted read model.

## Next tasks

1. Review the initial Go domain code and tests together.
2. Refine the C4 context and container diagrams in `SYSTEM_ARCHITECTURE.md`.
3. Agree the first backend module boundaries and dependency directions.
4. Create the first executable vertical slice only after the domain and flow are understood.

## Session log

### 2026-12-05 — Repository bootstrap

- Created initial repository structure and copied the reviewed product/domain documents.
- Added `README.md`, `CLAUDE.md`, `PROJECT_STATUS.md`, and an initial architecture draft.
- Added the first pure Go domain code for tank geometry and radar level calculation, with tests.
- The downloadable starter archive does not include a `.git` directory. Initialize Git locally on the developer's machine, then create an empty GitHub repository and push the first commit.
