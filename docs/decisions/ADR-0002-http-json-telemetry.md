# ADR-0002: Use HTTP + JSON for MVP Telemetry Ingestion

- **Status:** Accepted
- **Date:** 2026-12-05

## Context

The initial simulator sends a small telemetry envelope every five seconds per simulated device. The first goal is correctness, debuggability, and a clear API contract, not minimizing serialization bytes. The expected scale must still be measured in load tests.

## Decision

Use HTTP POST with JSON for simulator-to-backend telemetry in the MVP. Include a schema version, unique `event_id`, installation identity, sequence number, source measurement time, and raw radar distance.

## Consequences

- Payloads are human-readable and easy to inspect with ordinary HTTP tools.
- The contract is simple to test and document.
- JSON has more serialization and payload overhead than Protobuf, but that is acceptable until measurements demonstrate a bottleneck.
- The application/domain processing should not depend on JSON; other transports or encodings can be added later through adapters if justified.
