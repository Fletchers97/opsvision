# ADR-0001: Start the Backend as a Modular Monolith

- **Status:** Accepted
- **Date:** 2026-12-05

## Context

OpsVision needs clear internal boundaries but the MVP is small and is being built by one developer as a portfolio project. Starting with multiple networked services would add deployment, observability, network-failure, and data-consistency complexity before those problems are justified.

## Decision

Start with one Go backend process organized into cohesive modules and explicit interfaces. Keep the Device Simulator as a separate executable. Do not split backend modules into independently deployed microservices without measured operational or scaling reasons.

## Consequences

- Simpler local development, testing, and deployment.
- Clear domain/application/infrastructure boundaries can be tested within one process.
- Modules cannot be independently scaled while they remain in one process.
- A future extraction will require an explicit service contract and handling of distributed failure and data consistency.
