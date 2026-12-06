# OpsVision

**Industrial Asset Monitoring Platform**  
A portfolio project demonstrating Go backend engineering, domain modelling, telemetry ingestion, measurement validation, and a React dashboard.

> **Project status:** early development / architecture and domain foundations  
> **Development started:** 2026-12-05

## Product direction

OpsVision is a configurable industrial monitoring platform. The first end-to-end use case monitors a vertical cylindrical liquid storage tank using a simulated, top-mounted radar level transmitter.

The first version is a local demonstration. It does not connect to real industrial equipment and must not control physical pumps, valves, or other machinery. It is not a certified safety or industrial-control system.

## Current scope

- Go-based device simulator (planned as a separate executable).
- Go backend implemented initially as a modular monolith.
- PostgreSQL for backend persistence.
- React + TypeScript dashboard (planned).
- HTTP + JSON telemetry contract for the MVP.
- Deterministic simulator scenarios and automated tests.

See [Product Requirements](PRODUCT_REQUIREMENTS.md), [Domain Model](docs/domain/DOMAIN_MODEL.md), [System Architecture](docs/architecture/SYSTEM_ARCHITECTURE.md), and [Project Status](PROJECT_STATUS.md).

## Repository layout

```text
opsvision/
├── backend/                  # Go backend module
├── simulator/                # Go device simulator (planned)
├── frontend/                 # React + TypeScript dashboard (planned)
├── docs/
│   ├── architecture/         # C4 diagrams and architecture notes
│   ├── decisions/            # Architecture Decision Records (ADRs)
│   └── domain/               # Domain model
├── .github/workflows/        # CI workflows
├── PRODUCT_REQUIREMENTS.md
├── PROJECT_STATUS.md
└── CLAUDE.md
```

## Prerequisites

- Go 1.23 or newer for the initial backend exercises.
- Git.

PostgreSQL, Docker, Node.js, and AWS are not required for the first domain-logic exercise. They will be introduced when the corresponding phase begins.

## Run the current backend tests

From the `backend` directory:

```bash
go test ./...
```

## Current first coding slice

The initial Go code contains pure domain logic only:

- vertical-cylinder geometry and volume calculations;
- radar distance-to-liquid-height calculation;
- unit tests for valid and invalid inputs.

There is intentionally no HTTP server or database integration yet. We are establishing and testing domain rules before adding infrastructure.

## Working agreement

1. Read the project docs before making architectural changes.
2. Keep accepted decisions, proposals, and open questions distinct.
3. Make small, reviewable changes.
4. Add or update tests with code changes.
5. Run `gofmt` and `go test ./...` before committing Go changes.
6. Update `PROJECT_STATUS.md` at the end of each working session.
7. Do not add infrastructure or dependencies without a concrete requirement.
