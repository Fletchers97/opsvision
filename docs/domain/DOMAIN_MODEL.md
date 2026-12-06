# OpsVision — Domain Model

**Document ID:** DM-001  
**Version:** 0.4 (Consolidated Review Draft)  
**Status:** Core entities and relationships consolidated; detailed schema and selected business rules remain open for detailed design  
**Last updated:** 2026-12-04 (America/Edmonton)

---

## 1. Purpose

This document defines the core domain concepts in OpsVision, their responsibilities, relationships, lifecycle rules, and the rules for processing measurements.

It describes the business/domain model, not the final PostgreSQL schema or Go implementation. Database constraints, API payloads, module boundaries, and deployment decisions will be designed separately.

Terms marked **Proposed** or **Open** are not final decisions.

## 2. Domain Overview

The first MVP monitors one vertical cylindrical liquid storage tank using one simulated radar level sensor. The model is designed so that additional tanks, sensor installations, and equipment types can be added later without mixing physical assets, devices, and observations.

Core concepts:

- **Tank:** the physical vessel being monitored.
- **Sensor:** the physical measuring device.
- **SensorInstallation:** the record describing a particular period and configuration in which a Sensor is installed on a Tank.
- **Measurement:** an immutable observation produced by a SensorInstallation.
- **CurrentTankState:** the latest eligible state derived from measurements; initially it may be queried from measurement history rather than stored in a separate table.
- **Alert:** an actionable record created when a domain rule detects a condition that requires attention.

The simulator also has its own internal physical state (for example, true liquid volume). This is simulation state, not a measurement received by the backend. The backend must calculate its interpretation from the radar-style measurement and the persisted Tank/Installation configuration; it must not read the simulator's hidden true volume.

## 3. Conceptual Relationships

The diagram below shows the main domain relationships and their cardinalities. It is conceptual, not a final SQL schema.

```mermaid
erDiagram
    TANK ||--o{ SENSOR_INSTALLATION : has
    SENSOR ||--o{ SENSOR_INSTALLATION : used_in
    SENSOR_INSTALLATION ||--o{ MEASUREMENT : produces
    TANK ||--o{ ALERT : has
    SENSOR o|--o{ ALERT : may_be_about
    SENSOR_INSTALLATION o|--o{ ALERT : may_be_about
    MEASUREMENT o|--o{ ALERT : may_trigger
    TANK ||--o| CURRENT_TANK_STATE : exposes

    TANK {
        uuid id PK
        string code UK
        string name
        string site_or_location
        string geometry_type
        int internal_height_mm
        int internal_diameter_mm
        decimal warning_threshold_percent
        decimal critical_threshold_percent
        string operational_status
    }

    SENSOR {
        uuid id PK
        string code UK
        string sensor_type
        string manufacturer
        string model
        string serial_number
        string lifecycle_status
    }

    SENSOR_INSTALLATION {
        uuid id PK
        uuid sensor_id FK
        uuid tank_id FK
        int reference_height_mm
        timestamp installed_at
        timestamp removed_at
    }

    MEASUREMENT {
        uuid id PK
        uuid event_id UK
        uuid installation_id FK
        bigint sequence_number
        timestamp measured_at
        timestamp received_at
        int distance_mm
        string validation_status
    }

    CURRENT_TANK_STATE {
        uuid tank_id PK
        uuid last_confirmed_measurement_id FK
        decimal fill_percentage
        decimal volume_liters
        timestamp measured_at
    }

    ALERT {
        uuid id PK
        uuid tank_id FK
        uuid measurement_id FK
        string alert_type
        string severity
        string status
        timestamp created_at
    }
```

### 3.1 Relationship rules

- One Tank may have zero or many SensorInstallation records over its lifetime. Each SensorInstallation belongs to exactly one Tank.
- One Sensor may have zero or many SensorInstallation records over its lifetime. Each SensorInstallation belongs to exactly one physical Sensor.
- One SensorInstallation may produce zero or many Measurements. Each Measurement belongs to exactly one SensorInstallation.
- One Tank may have zero or many Alerts. Each Tank-scoped Alert belongs to exactly one Tank.
- An Alert may optionally reference the Sensor and/or SensorInstallation involved in the condition.
- One Measurement may trigger zero or many Alerts. An Alert may have no triggering Measurement (for example, a connectivity alert) or one primary triggering Measurement.
- One Tank may have zero or one CurrentTankState projection. A Tank has no confirmed current state until an eligible valid measurement is available.
- For the MVP, there is at most one current active SensorInstallation per Tank and at most one current active SensorInstallation per physical Sensor. Historical installations remain after they are closed.
- The initial MVP does not require a separate Site entity; a simple site/location value may be kept on Tank.

### 3.2 Installation effective period

A SensorInstallation is effective for measurement timestamps in the half-open interval `[installed_at, removed_at)`. If `removed_at` is null, the installation remains current. A Measurement may be associated with an installation only when its `measured_at` falls within that installation's effective period, subject to explicit handling of clock-skew/boundary exceptions in ingestion design. This prevents an old installation's delayed messages from being mistaken for measurements from a replacement Sensor.

The simulator must persist its sequence number across restarts for the same installation. A new installation starts a new sequence. Future physical-device integrations may need a device boot/session identifier if device sequence counters can reset.

### 3.3 Current state and historical data

Measurement is append-oriented history. CurrentTankState is a read model/projection derived from the latest eligible valid Measurement for the Tank's currently commissioned installation. If the new installation has not yet produced a valid measurement, the UI may show the prior last-known value as stale/unconfirmed with its source installation clearly identified; it must not present it as a fresh reading from the new Sensor. A delayed reading from an older installation never replaces the state of a newer active installation.

In the MVP, CurrentTankState may be queried from Measurement history rather than stored in a dedicated table. A persisted/materialized projection is a performance optimization to consider only after measurement justifies it.

## 4. Tank

### 4.1 Responsibility

`Tank` represents the physical storage vessel. It owns the tank's identity, physical geometry, operational lifecycle, and configured monitoring thresholds.

It does **not** own sensor connectivity, raw measurements, or a mutable current liquid volume.

### 4.2 Initial attributes

| Attribute | Meaning | Notes |
|---|---|---|
| `id` | Stable unique identity | UUID; never reused |
| `code` | Operator-facing asset code, e.g. `TANK-001` | Unique within the initial installation/site scope; exact uniqueness scope to be finalized |
| `name` | Human-readable name | Mutable descriptive field |
| `site/location` | Physical/logical location | MVP may keep this simple; dedicated Site entity is deferred |
| `geometry_type` | Tank geometry | MVP: `VERTICAL_CYLINDER` |
| `internal_height_mm` | Effective internal liquid height | Positive integer in millimetres |
| `internal_diameter_mm` | Internal diameter | Positive integer in millimetres |
| `bottom_type` | Bottom geometry | MVP simplification: `FLAT` |
| `warning_threshold_percent` | Warning threshold | Demo default: 80%; configurable per Tank |
| `critical_threshold_percent` | Critical threshold | Demo default: 95%; configurable per Tank |
| `operational_status` | Tank operational lifecycle | `ACTIVE`, `MAINTENANCE`, `DECOMMISSIONED` |
| `created_at`, `updated_at` | Record audit timestamps | UTC |

### 4.3 Derived geometry and liquid values

For the MVP vertical cylinder with a constant internal cross-section:

- Cross-sectional area: `A = π × (D / 2)²`.
- Liquid height: `liquid_height_mm = reference_height_mm - distance_mm`.
- Fill percentage: `liquid_height_mm / internal_height_mm × 100`.
- Volume in litres: `π × (D_mm / 2)² × liquid_height_mm / 1,000,000` (because 1 litre = 1,000,000 mm³). Do not clamp an impossible result into the valid range; classify it as invalid.

Geometric capacity is derived from geometry and is not stored as a duplicate field. A separate maximum operating/fill limit may be introduced later if the product needs to represent a working limit distinct from geometric capacity. The 80% and 95% dashboard thresholds are monitoring thresholds, not universal engineering or safety limits.

### 4.4 Identity and geometry lifecycle

- A commissioned Tank's geometry is immutable during normal operation.
- Replacing a physical Tank creates a new Tank identity; the previous Tank is retained as `DECOMMISSIONED` for historical traceability.
- A correction to mistakenly entered geometry requires an explicit, audited correction process; it is not an ordinary edit.
- Replacing a Sensor does not change the Tank identity, geometry, or operational status.
- Tank operational status is independent of Sensor lifecycle and connectivity.

### 4.5 Operational lifecycle

| Status | Meaning | Monitoring behaviour |
|---|---|---|
| `ACTIVE` | Tank is in operation | Normal monitoring applies |
| `MAINTENANCE` | Tank is temporarily out of normal operation | A Sensor may continue reporting, or may be intentionally disabled. Do not infer empty Tank or disconnected Sensor solely from this status |
| `DECOMMISSIONED` | Tank is permanently removed from service | Retain record and history; do not treat it as an active monitored asset |

Proposed allowed transitions:

- `ACTIVE` → `MAINTENANCE`
- `MAINTENANCE` → `ACTIVE`
- `ACTIVE` → `DECOMMISSIONED`
- `MAINTENANCE` → `DECOMMISSIONED`

`DECOMMISSIONED` is terminal for the same physical Tank identity. A replacement physical Tank receives a new ID.

A Tank status history/audit record is recommended so that status changes retain actor/reason/time information. The exact audit schema is still to be designed.

## 5. Sensor

### 5.1 Responsibility

`Sensor` represents the physical measuring device, independent of the Tank on which it is installed. The MVP device is a simulated radar level transmitter.

### 5.2 Initial attributes

| Attribute | Meaning | Notes |
|---|---|---|
| `id` | Stable unique identity | UUID |
| `code` | Operator-facing code, e.g. `RADAR-001` | Unique in its scope |
| `sensor_type` | Device type | MVP: `RADAR_LEVEL` |
| `manufacturer` | Manufacturer | Optional for simulated demo device |
| `model` | Model | Optional for simulated demo device |
| `serial_number` | Physical serial number | Optional for simulated device; unique when present and applicable |
| `lifecycle_status` | Administrative/device lifecycle | `ACTIVE`, `DISABLED`, `RETIRED` |
| `created_at`, `updated_at` | Audit timestamps | UTC |

### 5.3 Lifecycle versus connectivity

Sensor lifecycle, connectivity, and measurement quality are independent dimensions.

**Lifecycle (administrative state):**

- `ACTIVE`: commissioned/enabled and expected to report through a current active SensorInstallation.
- `DISABLED`: intentionally not expected to report (for example, temporarily removed for maintenance or awaiting reinstallation); no ordinary missing-telemetry alert should be raised.
- `RETIRED`: permanently removed from use; historical records remain and the physical device is not reactivated as a new identity.

**Connectivity (runtime-derived condition):**

- `UNKNOWN`: no qualifying live contact has yet been observed for the current installation.
- `ONLINE`: a recent, live, parseable telemetry message attributable to the known active installation has been received. The measurement value itself does not have to pass domain/physical validation.
- `STALE`: the latest qualifying live contact is older than the online threshold but not beyond the offline threshold.
- `OFFLINE`: no qualifying live contact has been observed within the offline threshold.
- `NOT_MONITORED`: lifecycle is `DISABLED` or `RETIRED`; no connectivity monitoring is expected.

**Measurement quality** is recorded separately on each Measurement as `VALID`, `SUSPECT`, or `INVALID`. For example, a Sensor can be `ACTIVE` and `ONLINE` while its latest measurement is `INVALID`: the platform knows the device is communicating, but the reported distance is not physically acceptable. Such a reading is retained for diagnostics and does not update the confirmed CurrentTankState. A malformed/unparseable envelope, or a message that cannot be attributed to a known active installation, does not count as contact.

Connectivity must not automatically change lifecycle. For example, a cable failure changes connectivity to `OFFLINE` while lifecycle remains `ACTIVE`. Likewise, an invalid distance does not by itself make the Sensor `OFFLINE`.

Initial demo defaults: telemetry every 5 seconds, `ONLINE` through 15 seconds since the latest qualifying live contact, `STALE` after 15 seconds through 60 seconds, and `OFFLINE` after 60 seconds. These values are configurable demo defaults, not industrial standards. For the MVP, freshness is based on the event's measurement/activity time (`measured_at`) from a parseable message associated with the active installation, with timestamp sanity checks. `received_at` is retained separately for delivery-latency diagnostics.

Backfilled/replayed historical messages must not make a Sensor appear `ONLINE`. A replayed message whose `measured_at` is outside the live freshness window does not refresh connectivity even if it has just been received by the backend. A future real-device integration may introduce an explicit heartbeat/transport-health signal, but that is outside the initial MVP.

## 6. SensorInstallation

### 6.1 Why it is a separate concept

A physical Sensor and its installation on a particular Tank are different concepts. The same Sensor may be removed and installed elsewhere; a Tank may have one Sensor replaced by another. The installation record preserves the calibration/reference configuration and its time period.

### 6.2 Initial attributes

| Attribute | Meaning | Notes |
|---|---|---|
| `id` | Installation identity | UUID |
| `sensor_id` | Physical Sensor | FK to Sensor |
| `tank_id` | Tank being monitored | FK to Tank |
| `reference_height_mm` | Vertical distance from the sensor's measurement reference point to the Tank bottom datum | Used to interpret `distance_mm` |
| `installed_at` | Start of installation period | UTC |
| `removed_at` | End of installation period | Nullable while current |
| calibration/configuration metadata | Installation-specific settings | Only fields required for MVP should be implemented initially |

### 6.3 Invariants and replacement behaviour

- A SensorInstallation belongs to exactly one Sensor and one Tank.
- A measurement references the SensorInstallation that was active when the measurement was taken.
- Closing an installation sets `removed_at`; it does not delete historical measurements.
- Replacing a radar creates a new Sensor identity and a new SensorInstallation for the existing Tank.
- Radar replacement alone does not change Tank operational status.
- For the MVP, allow at most one current active radar installation per Tank and at most one current active installation per physical Sensor. These are domain invariants to enforce in the database/API design.
- A reading from an old installation may be retained as history if `measured_at` falls within that installation's valid period, but it must not replace the current state associated with a newer active installation.

## 7. Measurement

### 7.1 Responsibility and immutability

A `Measurement` is one time-stamped observation produced by a specific SensorInstallation. Measurement History is append-oriented: new readings create new records; later readings do not rewrite earlier observations.

For the MVP, the canonical raw radar output is `distance_mm`, the distance from the installation's configured measurement reference point to the liquid surface.

### 7.2 Proposed attributes

| Attribute | Meaning | Notes |
|---|---|---|
| `id` | Internal database identity | UUID |
| `event_id` | Stable identity of the source event | Idempotency key; unique |
| `installation_id` | Installation that produced the reading | FK to SensorInstallation |
| `sequence_number` | Monotonic reading number | Scoped to one SensorInstallation |
| `measured_at` | Time the device made the observation | UTC device/simulator timestamp |
| `received_at` | Time backend received the message | UTC server timestamp |
| `distance_mm` | Raw radar distance | Preserve source value |
| `signal_quality/device_status` | Optional device-reported metadata | Only where the simulated/device contract defines it |
| `liquid_level_mm` | Backend-derived liquid height | Snapshot, nullable if not calculable |
| `fill_percentage` | Backend-derived fill percentage | Snapshot, nullable if not calculable |
| `volume_liters` | Backend-derived estimated volume | Snapshot, nullable if not calculable |
| `validation_status` | Processing/quality classification | `VALID`, `SUSPECT`, `INVALID` |
| `validation_reason` | Reason for suspect/invalid classification | Structured code plus explanatory detail preferred |
| `calculation_version` | Version of calculation rules | Allows historical interpretation |

The exact database numeric types, indexes, and payload schema will be defined during database/API design.

### 7.3 Validation outcomes

- `VALID`: passes structural, physical, and configured range checks.
- `SUSPECT`: is physically possible but appears implausible under configured operating/rate-of-change rules.
- `INVALID`: cannot be accepted as a valid physical observation, for example the derived height is outside the Tank geometry or the required installation configuration is unavailable/inconsistent.

Once an incoming message has enough identity/envelope information to be associated with a known installation, preserve the raw reading even if domain validation marks it `SUSPECT` or `INVALID`. Malformed/unparseable messages or messages that cannot be associated with a known installation may instead be rejected into a separate ingestion-diagnostics mechanism; exact handling is open for API design.

### 7.4 Derived calculation snapshot

The Measurement record should preserve both:

1. the raw source observation (`distance_mm` and source metadata); and
2. the backend's interpretation at the time (`liquid_level_mm`, `fill_percentage`, `volume_liters`, and `calculation_version`) when calculation is possible.

This is a historical calculation snapshot. It does not mean the values become the source of truth for later recalculations. If geometry or calibration is corrected through an audited process, historical snapshots remain identifiable as calculated under the earlier configuration/version.

### 7.5 Duplicate and idempotent delivery

The Simulator uses persistent local outbox storage (SQLite is the current proposal) and may retry a message when an acknowledgement is lost.

Backend rules:

- Same `event_id` and same canonical payload: treat as an idempotent retry; do not insert a second Measurement; return a successful acknowledgement indicating the event was already accepted.
- Same `event_id` but different payload: treat as an integrity conflict; do not overwrite the first record; log/quarantine the conflict for investigation.
- Different `event_id` but the same `(installation_id, sequence_number)`: treat as a sequence conflict; do not silently accept two distinct events with one sequence.
- A new `event_id` with a new sequence can proceed through validation and persistence.

Database uniqueness should protect `event_id` and the pair `(installation_id, sequence_number)`. Exact HTTP status/response contract will be specified in API design.

### 7.6 Ordering and Current Tank State

Store both `measured_at` and `received_at`; arrival order is not the event order. `sequence_number` orders readings within one SensorInstallation and is unique within that installation. The simulator must persist its sequence across its own restarts for the MVP. A new SensorInstallation starts a new sequence. Sequence reset/boot-epoch behaviour for future physical devices is an open integration concern.

- All non-duplicate readings associated with a known installation may be retained in history, including valid late-arriving readings and invalid/suspect readings.
- A delayed/out-of-order reading must not roll back the current state.
- A reading from an old/closed installation must not replace the current reading from the currently commissioned installation.
- `VALID` readings may advance the last confirmed current state when they are newer than the currently applied reading for the active installation.
- `INVALID` readings never update the confirmed current state.
- `SUSPECT` readings are preserved and shown as the latest reported/suspect observation, while the last confirmed state remains available separately. The exact operator confirmation/automatic-clear policy is still open.

For the MVP, Current Tank State may be obtained by querying the latest eligible valid Measurement. A persisted/materialized state table or cache can be introduced later if measured performance justifies it.

## 8. CurrentTankState

### 8.1 Responsibility

CurrentTankState is a read model/projection for the operator's current view of a Tank. It is conceptually distinct from Measurement History.

It may contain or expose:

- Tank identity;
- last confirmed Measurement identity;
- current confirmed level, percentage, and volume;
- measurement time and receipt time;
- Sensor connectivity state (derived from fresh live contact);
- confirmed-measurement freshness state (derived from the timestamp of the last eligible VALID reading);
- most recent reported observation and its quality (`VALID`, `SUSPECT`, or `INVALID`), if useful for the dashboard;
- an explicit indication that the confirmed value is stale or unavailable.

These are independent. For example, the Sensor can be `ONLINE` because it is sending messages, while the confirmed tank value is stale because recent measurements are all `INVALID` or `SUSPECT`.

The Dashboard should not present an old measurement as live. If no recent live reading exists, preserve the last confirmed value but mark its freshness as `STALE`/`OFFLINE` and show its measurement timestamp. The current-state query must not simply use the last received message; it must select the latest eligible reading by installation validity and source sequence/time rules. The latest `SUSPECT` observation may be shown separately from the last confirmed state.

The first MVP does not require a dedicated physical `current_tank_state` table. A query/projection over Measurement and SensorInstallation may be sufficient. A materialized table is a performance optimization, not an initial domain requirement.

## 9. Alert

An Alert represents an **episode of a condition** that requires operator attention. It is not a new record for every telemetry reading while the same condition remains active.

Initial candidate alert types:

- Tank fill threshold crossed (`WARNING` / `CRITICAL`).
- Rate-of-change anomaly detected.
- Sensor connectivity stale/offline.
- Sensor measurement invalid or repeated suspect measurements.

### 9.1 Lifecycle and operator actions

The initial lifecycle is:

- `OPEN`: the condition has been detected and requires attention.
- `ACKNOWLEDGED`: an operator has acknowledged seeing/accepting the alert. This does **not** mean the underlying condition has been fixed.
- `RESOLVED`: the condition has cleared or an authorized operator has recorded that it has been handled.

Acknowledgement and resolution are separate actions. An alert may be automatically resolved while still unacknowledged; the record must preserve whether it was acknowledged and by whom, if applicable.

`SNOOZE` is not an Alert lifecycle status. It is a notification-delivery preference that may suppress or defer reminders for a period without changing the underlying Alert condition. Snoozing must not delete, resolve, or hide the active condition from the alert centre.

### 9.2 Resolution policy depends on alert type

The resolution rule must be explicit and configurable by alert type/rule. A universal “everything closes automatically” or “everything requires a manual click” policy is not appropriate.

Initial policy direction:

- **Observable threshold conditions** (for example, high tank level): may auto-resolve when the measured condition returns to a configured recovery range and remains there for a defined stability period or number of consecutive valid readings. Use hysteresis between open and clear thresholds to avoid rapid open/close flapping. The exact recovery thresholds and stability rules are still open.
- **Connectivity conditions** (for example, Sensor OFFLINE): may auto-resolve after fresh live contact is re-established according to the connectivity policy. Replayed historical messages do not constitute recovery.
- **Measurement-quality/anomaly conditions**: may auto-resolve after an appropriate sequence of healthy readings if the condition is observable from telemetry. Conditions requiring inspection or confirmation of physical work may require manual resolution with an operator and reason recorded.

Automatic resolution records `resolution_method = AUTO`; manual resolution records `resolution_method = MANUAL` plus the operator and a reason. Acknowledgement records the operator and time separately.

### 9.3 Deduplication and recurrence

Repeated observations of the same continuously active condition should update/refresh the existing Alert episode (for example, `last_occurred_at` and `occurrence_count`) rather than create a new alert on every five-second reading. A new episode may be created after the previous episode has been resolved and the condition occurs again. Exact grouping keys, severity escalation/downgrade, and recurrence windows will be specified in the alert design.

### 9.4 Proposed attributes

- `id`;
- `tank_id`;
- optional `sensor_id` and `installation_id`;
- optional `measurement_id` that first triggered the Alert;
- `alert_type`;
- `severity`;
- `status` (`OPEN`, `ACKNOWLEDGED`, `RESOLVED`);
- `created_at`, `last_occurred_at`, `acknowledged_at`, `resolved_at`;
- `occurrence_count`;
- optional `acknowledged_by` and `resolved_by`;
- `resolution_method` (`AUTO` or `MANUAL`, when resolved);
- optional `resolution_reason`;
- human-readable summary and diagnostic reason.

These are domain-level fields; the final relational schema and audit/event representation will be decided during database and system architecture design.

## 10. Core Processing Rules

1. Receive an HTTP/JSON telemetry envelope.
2. Validate that the event can be parsed and associated with a known SensorInstallation.
3. Check `event_id` idempotency and sequence uniqueness.
4. Preserve the raw source observation once the event has a valid identity/installation association.
5. Validate the installation period, Sensor lifecycle, Tank status, timestamps, radar distance, and derived geometry.
6. Calculate liquid height, fill percentage, and volume where possible.
7. Classify the reading as `VALID`, `SUSPECT`, or `INVALID` and preserve a reason where applicable.
8. Persist the Measurement and any related alert/state updates transactionally as appropriate.
9. Advance the confirmed CurrentTankState only if the Measurement is valid, belongs to the active commissioned installation, and is newer than the currently applied reading.
10. Acknowledge the Simulator only after the durable database transaction has committed, or acknowledge a verified duplicate idempotently.
11. Update Sensor connectivity from fresh, parseable live telemetry attributable to a known active installation, independently of domain-level measurement validity; do not refresh connectivity from replayed historical messages.

Exact transaction boundaries, alert creation strategy, and invalid-message quarantine design will be documented in the system architecture and API design.

## 11. Key Invariants

- Tank geometry and Sensor installation calibration are distinct.
- Sensor lifecycle, Sensor connectivity, and Measurement quality are distinct. A Sensor may be `ACTIVE` and `ONLINE` while an individual Measurement is `INVALID` or `SUSPECT`.
- Tank operational status and Sensor lifecycle are distinct.
- Replacing a Sensor does not replace or change the Tank.
- A Measurement belongs to one SensorInstallation, not merely to a Sensor code.
- Measurement history is retained; a new reading does not overwrite an old reading.
- `event_id` identifies a source event; `sequence_number` orders events within an installation.
- A duplicate event is acknowledged idempotently, not inserted twice.
- A late reading may be retained but must not roll back current state.
- An invalid reading is preserved when it can be associated with a known installation, but it cannot update confirmed current state.
- A suspect reading is visible to the operator but must not silently replace the last confirmed state.
- The Dashboard must distinguish latest reported/suspect information from last confirmed state and must show stale/offline freshness explicitly.
- Sensor connectivity and confirmed measurement freshness are independent; `ONLINE` does not guarantee that the latest confirmed Tank value is fresh.

## 12. Open Questions for Detailed Design

1. Exact representation of SensorInstallation effective periods and how to handle boundary timestamps during replacement.
2. Whether `SUSPECT` readings can ever be confirmed automatically, and what happens after a later valid reading. Current MVP direction: show the latest suspect reading separately, but leave the last confirmed CurrentTankState unchanged until a valid reading is applied.
3. Exact rate-of-change calculation, flow-rate assumptions, tolerances, and alert suppression/deduplication.
4. Treatment of malformed payloads or telemetry from unknown/retired installations (rejected-message table, structured logs, or quarantine store).
5. Whether device sequence needs a boot/session identifier for real hardware that may reset counters.
6. Exact source and semantics of radar signal quality, if included in the simulator contract.
7. Tank code uniqueness scope and whether a dedicated `Site` entity is required in MVP.
8. Exact data retention and cleanup policies for local SQLite outbox and historical database records.
9. Whether and when CurrentTankState should become a persisted projection.
10. Exact audit model for Tank status, geometry correction, Sensor lifecycle, and SensorInstallation changes.
11. Exact heartbeat/transport-health mechanism for future physical devices; the MVP uses freshness of parseable live telemetry envelopes and `measured_at` timestamp sanity checks.

## 13. Revision History

| Version | Date | Changes |
|---|---|---|
| 0.1 | 2026-12-04 | Initial consolidated Domain Model draft based on reviewed OpsVision product discussions. |
| 0.2 | 2026-12-04 | Clarified that Sensor connectivity is based on recent, parseable live telemetry from a known active installation, independently of domain-level Measurement validity. A device can be ONLINE while reporting INVALID/SUSPECT readings; malformed or replayed historical messages do not refresh connectivity. |
| 0.3 | 2026-12-04 | Defined the initial Alert lifecycle and agreed that resolution policy depends on alert type: observable conditions may auto-resolve after recovery criteria are met, while conditions requiring human inspection may require manual resolution. Acknowledgement is separate from resolution; snooze is a notification preference, not an Alert status. Exact recovery, hysteresis, deduplication, and escalation rules remain open. |
| 0.4 | 2026-12-04 | Consolidated conceptual cardinalities and relationship rules; documented installation effective periods, current-state projection semantics, and the distinction between alert-triggering and non-measurement alerts. Clarified derived litre conversion and the MVP single-active-installation invariants. |
