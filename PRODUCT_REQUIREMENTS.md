# OpsVision — Product Requirements Document

**Document ID:** PRD-001  
**Version:** 1.4 (Reviewed Draft)  
**Status:** Product direction and initial MVP scope agreed; Domain Model in progress  
**Last updated:** 2026-12-04 (America/Edmonton)  
**Product:** OpsVision — Industrial Asset Monitoring Platform

---

## 1. Purpose of This Document

This document describes the problem, intended users, product scope, core capabilities, and initial acceptance criteria for OpsVision.

It is the product-level source of truth. It explains **what** the product should do and **why**. Detailed component boundaries, deployment topology, API contracts, database schemas, and implementation decisions will be documented separately.

Any requirement marked **Proposed** must be reviewed before it is treated as a final commitment.

## 2. Product Summary

OpsVision is a portfolio-grade industrial asset monitoring platform intended to be adaptable to different types of industrial assets and operating environments.

The first product vertical will focus on liquid storage tank monitoring. This provides a concrete, demonstrable use case while keeping the longer-term product direction broader than oil-and-gas storage alone. The initial demonstration may use an Alberta oilfield-style operating scenario, but the product should not be described or architected as exclusively for the oil-and-gas industry.

The platform receives telemetry from simulated devices, validates and stores readings, evaluates operating conditions, creates alerts for abnormal situations, and presents current and historical information in a web dashboard. The first simulator will model vertical cylindrical tanks with top-mounted radar level transmitters. It will model tank-level changes and the sensor's reported distance to the liquid surface in a deterministic, configurable way so that the same scenarios can be reproduced during development, demonstrations, and automated tests.

Future versions may extend the platform to additional asset types (for example, pumps, compressors, generators, or other monitored industrial equipment). These are future extension directions, not requirements for the first MVP.

**Primary engineering focus:** Correct and explainable measurement from the simulated physical tank through the radar-style sensor output to backend calculations and dashboard presentation. Secondary engineering goals are Go backend design, data modelling, event ingestion, reliability, testing, observability, and practical full-stack integration.

**Important limitation:** OpsVision is an educational and portfolio project. It is not an industrial control system, is not certified for safety-critical use, and must not control real pumps, valves, or other physical equipment.

## 3. Problem Statement

Operators of industrial storage facilities need a convenient way to understand the state of distributed assets without manually checking every tank or device.

A monitoring platform can help an operator answer questions such as:

- Which tanks are operating normally?
- Which tanks are nearing their configured capacity threshold?
- Has a tank's measured level changed unexpectedly?
- Which sensors have stopped reporting?
- Which devices have low battery or appear to be malfunctioning?
- What happened to a particular tank over a selected period?

OpsVision will demonstrate how a software platform can collect telemetry from industrial assets, turn raw readings into useful operational information, and make that information available through a dashboard. The first demonstrable asset type is a liquid storage tank; support for other asset types will be considered as the domain model evolves.

## 4. Product Goals

### 4.1 Primary Goals

1. Build a complete, demonstrable application with a Go backend and a React/TypeScript frontend.
2. Simulate liquid storage tanks and their sensors without requiring physical hardware as the first supported industrial asset use case.
3. Receive, validate, process, and persist telemetry readings.
4. Display current tank state, historical readings, and operational alerts.
5. Demonstrate sound engineering practices: clear module boundaries, automated tests, data integrity, error handling, observability, and documented architectural decisions.
6. Provide a reproducible local development and demonstration environment.

### 4.2 Portfolio Goals

The project should provide credible evidence that its author can:

- design and explain a backend application architecture;
- implement APIs and domain logic in Go;
- model relational data and use PostgreSQL correctly;
- reason about duplicate, delayed, invalid, and out-of-order events;
- write unit, integration, and end-to-end tests;
- measure performance rather than make unsupported scalability claims;
- build and integrate a usable frontend;
- use AI coding tools while reviewing and understanding the generated code.

### 4.3 Non-Goals

The initial local prototype will not include user registration, login, password management, or role-based access control. It will operate as a single-operator demonstration. Authentication and authorization are deferred until after the core monitoring workflow is working and must be implemented before any public deployment that exposes protected application data or administrative functions.

The initial product will not:

- connect to real industrial sensors or production oilfield equipment;
- control pumps, valves, motors, or other physical equipment;
- provide certified safety, environmental, or regulatory protection;
- model real fluid dynamics or predict actual industrial incidents;
- integrate with vendor-specific SCADA, PLC, or industrial control protocols;
- process real customer, location, or operational data;
- attempt to implement every possible industrial monitoring use case in the first release; extensibility is a design consideration, not a promise of universal asset support.

## 5. Intended Users and Roles

The first version will model a small industrial operator that monitors a collection of liquid storage tanks across one or more sites. The broader product direction is multi-industry, but the first user workflows and domain model will be grounded in this tank-monitoring use case.

### 5.1 Operator

The initial local prototype has one assumed operator and does not require an account or login. The operator uses the dashboard to:

- review the overall status of monitored tanks;
- identify warnings and critical conditions;
- inspect an individual tank's current state and history;
- acknowledge or resolve an alert in the application;
- understand whether a sensor is online and reporting.

### 5.2 Administrator

For the initial local prototype, the administrator is the same single operator; there is no separate account or role model. Later, an authenticated administrator may manage sites, tanks, sensor assignments, thresholds, and simulator scenarios.

**Scope note:** User registration, login, password management, role-based access control, and multi-tenant administration are deferred until the core measurement and monitoring workflow is implemented and tested. Authentication and appropriate access controls are mandatory before a public deployment exposes protected data or administrative operations.

## 6. Core Domain Concepts

The following are product concepts, not final database table definitions.

### 6.1 Site

A physical or logical location that groups monitored tanks. Example: `North Yard`.

### 6.2 Tank

The first supported tank geometry is a **vertical cylinder with a constant internal cross-section and a flat-bottom simplification**. This keeps the initial volume calculation deterministic and understandable. More complex geometries (including horizontal cylinders, domed ends, and irregular vessels) are outside the first MVP.

A tank has attributes such as:

- immutable unique identifier;
- display name and asset code;
- site/location;
- internal diameter and effective straight-side height;
- geometric capacity in litres, derived from the geometry rather than stored as a duplicate value;
- configured warning and critical thresholds;
- operational lifecycle status (for example, active, maintenance, or decommissioned).

**Tank identity and geometry lifecycle:** once a physical tank has been commissioned in OpsVision, its geometry is treated as immutable during normal operation. Replacing the physical tank creates a new Tank record with a new identity; the previous Tank is retired/decommissioned so its sensor assignments, measurements, and alerts remain historically traceable. A sensor can be replaced without replacing the Tank: the old Sensor record is retired and a new Sensor record/installation is associated with the existing Tank. If an entered geometry value is later found to be incorrect, it must be corrected through an explicit, audited data-correction process rather than an ordinary edit.

**Independent Tank and Sensor states:** a Tank has an operational lifecycle status (`active`, `maintenance`, or `decommissioned`). A Sensor has a separate lifecycle/administrative status (for example, `active`, `disabled`, or `retired`). Separately, Sensor connectivity is a runtime condition derived from telemetry recency (for example, `online`, `stale`, or `offline`); it must not be conflated with whether the Sensor is intentionally enabled or disabled.

When a Tank is in `maintenance`, the platform must not assume that the Sensor is disconnected or that the Tank is empty. The Sensor may continue reporting, or it may be intentionally disabled as part of the maintenance activity. If it continues reporting, valid readings can still be stored and evaluated. If it is intentionally disabled, the platform must not raise a missing-telemetry alert merely because the disabled Sensor is not reporting. Exact simulator behaviour for maintenance scenarios will be specified in the detailed design.

When a Tank is `decommissioned`, it is no longer an actively monitored asset, but its identity and historical records remain available for traceability. Detailed rules for handling late-arriving readings after decommissioning will be specified in the detailed design.

For the initial vertical-cylinder model, volume is calculated from the liquid height and the cylinder cross-sectional area. The model intentionally excludes sloped or dished bottoms, internal obstructions, thermal expansion, foam, and tank deformation. These are possible future refinements, not MVP requirements.

### 6.3 Sensor / Device

The first simulated instrument is a **top-mounted, non-contact radar level transmitter**. In real instruments, the radar transmitter emits electromagnetic energy, processes the reflected signal, and estimates the distance to the liquid surface (or a configured level-related process value). The instrument's available output depends on its configuration and model.

For the OpsVision MVP, the simulated device will publish one canonical measurement: **distance from the configured radar measurement reference point to the liquid surface, in millimetres (`distance_mm`)**. This is a deliberate interface choice for the demo, not a claim that every real radar transmitter exposes only distance.

The sensor installation configuration will define the calibrated reference height (`reference_height_mm`): the vertical distance from that sensor's measurement reference point to the tank's bottom datum. This is installation/calibration data associated with the sensor, not an intrinsic tank geometry property. The backend can then derive liquid height as `reference_height_mm - distance_mm`, validate the result against the tank's geometry, and calculate fill percentage and volume.

Sensor lifecycle/administrative status is distinct from runtime connectivity status. The MVP lifecycle values are `active`, `disabled`, and `retired`. An `active` Sensor is expected to report, but it may independently be `online`, `stale`, or `offline` depending on the recency of qualifying live telemetry messages, independently of measurement quality. A newly activated Sensor that has not yet produced a qualifying live telemetry message has connectivity `unknown`. A `disabled` or `retired` Sensor is `not_monitored`; it must not generate an ordinary missing-telemetry alert. Loss of connectivity must never automatically change the Sensor lifecycle status: for example, a cable failure changes connectivity to `offline` while lifecycle remains `active`.

For the initial simulator, the expected measurement interval is five seconds. Proposed default freshness thresholds are `online` through 15 seconds since the latest qualifying live telemetry contact, `stale` after 15 seconds and through 60 seconds, and `offline` after 60 seconds. These are demo defaults, not industrial standards, and should be configurable. Backfilled/replayed historical messages must not make a Sensor appear online; connectivity should reflect the recency of live device activity, not merely the time an old message was received by the backend.

Replacing a radar creates a new Sensor identity and a new SensorInstallation associated with the existing Tank; the old Sensor and its measurements remain historically traceable. Replacing a radar alone does not change the Tank operational status. During replacement, the Tank may remain `active` while the old Sensor is disabled/retired and the new installation is commissioned.

A device may also report health/quality metadata, such as:

- measurement status (for example, valid, out-of-range, or sensor-fault);
- battery level, if the scenario models a battery-powered device;
- device identity and message identity/sequence;
- measurement timestamp.

The simulator will model the instrument's output behaviour; it will not numerically simulate electromagnetic wave propagation or radar signal processing. The telemetry contract will be specified in the API design phase.

### 6.4 Telemetry Reading

A Measurement is an immutable, time-stamped observation produced by a specific SensorInstallation. For the MVP, the canonical raw observation is the radar distance to the liquid surface in millimetres (`distance_mm`). Each message must include a unique event identity and the measurement time (`measured_at`). The backend adds its own receipt time (`received_at`) so delayed delivery can be distinguished from when the physical/simulated measurement occurred.

The backend interprets the raw distance using the installation's reference height and the associated Tank geometry to derive liquid height, fill percentage, and estimated volume. Raw observations and derived/current state must be conceptually distinct: historical readings are retained, while the current Tank state is advanced only by a newer valid measurement. A delayed or replayed historical reading may be stored in Measurement History but must not replace a newer current state.

The exact Measurement schema, including whether derived values are stored as an immutable calculation snapshot, sequence-number rules, quality classification, and treatment of invalid readings, will be decided in Domain Model and API design. Readings must not be silently overwritten by later readings.

### 6.5 Alert

An Alert represents an episode of an operational condition that deserves attention (for example, high fill level, unexpected level decrease, or device communication loss). Repeated readings while the same condition remains active should update the same alert episode rather than create a new alert for every telemetry interval.

The initial lifecycle is `OPEN` → `ACKNOWLEDGED` → `RESOLVED`, with acknowledgement and resolution treated as separate facts. Acknowledgement means an operator has seen the alert; it does not mean the condition is fixed. Resolution policy depends on alert type: observable conditions may resolve automatically after configured recovery criteria are met, while conditions requiring physical inspection or human confirmation may require manual resolution with a recorded reason. Automatic and manual resolution must be distinguishable in the audit history.

Snoozing, if implemented, affects notification reminders only; it does not change the underlying alert status or remove the alert from the alert centre. Exact alert-specific recovery thresholds, hysteresis, stability periods, deduplication, and escalation rules will be defined during detailed design. OpsVision alerts are monitoring aids and do not replace certified safety or control systems.

### 6.6 Simulation Scenario

A reproducible set of rules that controls how a virtual tank and its sensor behave. Examples include normal operation, filling, draining, leakage, maintenance/idle, sensor failure, and communication loss.

## 7. Key User Workflows

### Workflow A — Monitor the Facility

1. The operator opens the dashboard.
2. The dashboard displays the monitored tanks and their latest known state.
3. The operator can distinguish normal, warning, critical, and offline conditions.
4. The operator selects a tank to inspect more detail.

### Workflow B — Investigate a Tank

1. The operator opens a tank details page.
2. The application displays tank capacity, latest fill level, sensor state, and recent readings.
3. The operator reviews a time-series chart and related alerts.

### Workflow C — Detect an Abnormal Condition

1. The simulator produces readings for a configured scenario.
2. The backend validates and processes incoming telemetry.
3. The backend evaluates configured rules.
4. When a rule is met, the application records an alert.
5. The alert becomes visible in the dashboard.

### Workflow D — Reproduce a Scenario

1. A developer or authorized demo user selects a simulator scenario.
2. The simulator applies the scenario to one or more virtual tanks.
3. The same scenario can be run again with the same configuration or seed for repeatable testing.
4. The backend and dashboard show the resulting readings and alerts.

## 8. Functional Requirements

Priority meanings:

- **Must:** required for the first useful end-to-end MVP.
- **Should:** valuable, but may follow the first working vertical slice.
- **Could:** optional enhancement if time and learning value justify it.

### 8.1 Tank and Device Monitoring

| ID | Requirement | Priority |
|---|---|---|
| FR-001 | The application must represent tanks with a unique ID, name, site, nominal capacity, and configurable per-tank alert thresholds. The initial demonstration defaults are Warning at 80% and Critical at 95%; these are configurable examples, not universal industrial limits. | Must |
| FR-002 | Each monitored tank must be associated with a sensor/device identity. | Must |
| FR-003 | The dashboard must display the latest known fill level and last-received reading time for each tank. | Must |
| FR-004 | The dashboard must distinguish normal, warning, critical, and offline states. | Must |
| FR-005 | A user must be able to open a tank details view and inspect its recent telemetry history. | Must |
| FR-006 | The system should support grouping tanks by site. | Should |

### 8.2 Device Simulation

| ID | Requirement | Priority |
|---|---|---|
| FR-010 | A separate Go simulator executable must create and run virtual tanks and their simulated devices. | Must |
| FR-011 | The simulator must support configurable vertical-cylinder geometry (internal diameter and effective height), reference height, and initial liquid volume or fill level. | Must |
| FR-012 | The simulator must model filling and draining using explicit flow rates, elapsed time, and physical volume limits. | Must |
| FR-013 | The simulator must support an idle/normal scenario in which the level remains stable within a configurable tolerance. | Must |
| FR-014 | The simulator should support abnormal scenarios such as leakage, sensor failure, and communication loss. | Should |
| FR-015 | Scenario parameters must be configurable through a local configuration file for the initial MVP; they must not depend solely on arbitrary random numbers. | Must |
| FR-019 | The simulator must validate its configuration at startup and report actionable errors for missing, invalid, or inconsistent settings. | Must |
| FR-016 | The simulator should support repeatable runs using a fixed seed and/or controlled simulation time. | Should |
| FR-017 | The simulator must be able to generate a configurable number of virtual devices and a configurable telemetry interval. | Must |
| FR-018 | The simulator must send radar-style distance measurements (`distance_mm`) and device metadata to the backend using a documented interface. HTTP/JSON is the proposed first transport. | Must |

### 8.3 Telemetry Ingestion and Processing

| ID | Requirement | Priority |
|---|---|---|
| FR-020 | The backend must expose an endpoint for receiving device telemetry. | Must |
| FR-021 | The backend must validate message identity, device/tank association, distance measurement range, measurement status, and timestamps. | Must |
| FR-022 | Invalid telemetry must be rejected or quarantined with a traceable reason; it must not silently corrupt tank state. | Must |
| FR-023 | The system must retain historical telemetry readings. | Must |
| FR-024 | The system must define and test how duplicate messages are handled. | Must |
| FR-025 | The system must define and test how delayed or out-of-order messages affect the latest tank state. | Must |
| FR-026 | The backend must derive liquid height, fill percentage, and estimated volume from accepted distance readings and the configured tank geometry/reference height, then calculate operational state from domain rules. | Must |
| FR-027 | The backend should expose a health/readiness endpoint for operational checks. | Should |

### 8.4 Alerts

| ID | Requirement | Priority |
|---|---|---|
| FR-030 | The system must create an alert when a tank crosses its configured warning or critical fill threshold. | Must |
| FR-031 | The system should detect an unexpected level decrease according to a documented rule. | Should |
| FR-032 | The system should detect a device that has not reported within its configured communication timeout. | Should |
| FR-033 | Each alert must include a type, severity, related tank/device, creation time, and human-readable description. | Must |
| FR-034 | The dashboard must display active and historical alerts. | Must |
| FR-035 | The system should distinguish operator acknowledgement from resolution; resolution may be automatic or manual according to the alert type and documented recovery policy. | Should |
| FR-036 | The system should record how an alert was resolved (`AUTO` or `MANUAL`) and preserve acknowledgement/resolution timestamps and operator identity where applicable. | Should |
| FR-037 | Repeated observations of one continuously active condition should be deduplicated into one alert episode rather than generating an alert on every telemetry interval. | Must |
| FR-038 | Notification snoozing, if implemented, must not resolve or remove the underlying alert. | Should |

### 8.5 Dashboard

| ID | Requirement | Priority |
|---|---|---|
| FR-040 | The frontend must provide an overview of monitored tanks and their statuses. | Must |
| FR-041 | The frontend must provide a tank details view with recent readings. | Must |
| FR-042 | The frontend must display a time-series chart for tank level history. | Must |
| FR-043 | The frontend must display alerts and their severity. | Must |
| FR-044 | The dashboard should receive live updates without requiring a full page refresh. Server-Sent Events are the proposed first option. | Should |
| FR-045 | A simulator control view should allow a demo user to start, stop, or select supported scenarios. This UI is deferred until after the configuration-driven simulator and core measurement workflow are working. | Could |

## 9. Non-Functional Requirements

### 9.1 Correctness and Data Integrity

- The simulator must maintain a physical tank state as a volume in litres and must not add or remove more volume than the configured capacity and available contents allow.
- For the first vertical-cylinder geometry, the liquid height is derived from volume using the constant internal cross-sectional area.
- The simulated radar measurement is the distance from the configured reference point to the liquid surface. The backend derives liquid height, fill percentage, and estimated volume from the received distance and tank configuration.
- Derived liquid height and fill percentage must remain within the valid geometric range; out-of-range sensor readings must be rejected or marked invalid rather than silently clamped into a normal reading.
- All persisted timestamps must use UTC and a consistent representation.
- Duplicate and out-of-order telemetry behaviour must be explicit, documented, and covered by tests.
- Database schema changes must be introduced through versioned migrations.

### 9.2 Reliability and Error Handling

- A temporary backend or database failure must not cause the simulator to silently treat unsent telemetry as successfully delivered.
- API errors must be structured and understandable.
- Logs must contain enough context to investigate failures without exposing secrets.
- The application must handle a device that stops reporting without crashing the overall platform.

### 9.3 Security

- Input received from devices and clients must be validated.
- Secrets and credentials must not be committed to Git.
- The local single-operator prototype may run without user login and must bind to a safe local development environment.
- Before public deployment, the application must use HTTPS, appropriate secret/configuration management, and authentication/authorization for protected data and administrative operations.
- The initial project must not expose endpoints that can control real industrial equipment.

### 9.4 Maintainability

- Backend modules must have clear responsibilities and controlled dependencies.
- Business rules should be testable without requiring a live database or cloud environment where practical.
- Code formatting, static checks, and tests should run automatically in CI.
- Important architectural choices must be recorded as Architecture Decision Records (ADRs).

### 9.5 Performance and Scale Testing

The project should include a repeatable load-test profile that can simulate up to 5,000 virtual devices. For example, if each device sends one reading every five seconds, the aggregate offered load is approximately 1,000 readings per second.

This is a **test target**, not a claim that the initial implementation already supports that throughput. Results must document the test environment, message rate, error rate, and latency percentiles. Any performance claims in the README must be based on measured results.

## 10. Initial Product Status Model

The initial dashboard may use the following derived states. For the first demonstration, each tank defaults to a Warning threshold of 80% fill and a Critical threshold of 95% fill. Thresholds must be configurable per tank; these defaults are demonstration settings and must not be presented as universal industrial or safety limits:

- **Normal:** latest accepted reading is within configured operating thresholds and the device is reporting.
- **Warning:** a warning threshold or warning rule has been triggered.
- **Critical:** a critical threshold or critical rule has been triggered.
- **Offline:** no valid reading has been received within the configured reporting timeout.
- **Unknown:** the system does not yet have enough valid information to determine the state.

The exact precedence when multiple conditions apply will be specified in the domain design and tested.

## 11. Initial Simulator and Measurement Model

### 11.1 Physical Tank Model

The simulator maintains the tank's **true physical state** as a volume in litres. A basic level-change model is:

`new_volume_l = previous_volume_l + (inflow_rate_l_per_min - outflow_rate_l_per_min) * elapsed_time_min`

The simulator must enforce physical limits so that volume does not fall below zero or exceed nominal capacity. Rates and units must be explicit and consistent.

For the first vertical-cylinder model, the internal cross-sectional area is:

`area_m2 = PI * (internal_diameter_m / 2)^2`

The liquid height is then:

`liquid_height_m = volume_m3 / area_m2`

Unit conversions must be explicit (1 m³ = 1,000 litres; 1 m = 1,000 mm). The initial model assumes a constant internal diameter and flat bottom.

### 11.2 Simulated Radar Measurement

The simulated radar device converts the simulator's true liquid height into a distance measurement:

`true_distance_mm = reference_height_mm - true_liquid_height_mm`

The reported distance may include configurable, bounded measurement error/quantization to make test scenarios more realistic. Noise must be deterministic when a fixed random seed is used, and it must not obscure the underlying physical scenario. A sensor-fault scenario may emit an invalid/out-of-range measurement or an explicit fault status. The simulator does not model electromagnetic propagation or the radar echo algorithm itself.

For the MVP telemetry contract, `distance_mm` is the canonical measurement published by the device. The backend uses the tank's configured reference height and geometry to derive the liquid height, fill percentage, and estimated volume. This keeps the device measurement separate from application-level interpretation.

### 11.3 Simulator Configuration Approach

The first simulator version will be configured through a local configuration file rather than a dedicated web control interface. This keeps the first implementation focused on the physical tank model, radar-style measurement, telemetry delivery, and backend correctness.

The configuration will describe the virtual tanks and devices, including (as applicable):

- tank and device identifiers;
- tank geometry and radar reference height;
- initial liquid volume;
- scenario type and configured inflow/outflow or leak rates;
- telemetry reporting interval;
- communication timeout and measurement-quality settings;
- optional deterministic seed or simulation-time settings for repeatable runs.

The simulator must validate configuration values at startup and fail with clear, actionable errors rather than silently substituting unsafe or unexplained defaults. The configuration file format (for example, YAML or JSON), schema/versioning strategy, and exact field structure will be decided during technical design and recorded in an ADR. The configuration file is development/demo input; secrets must not be stored in it or committed to the repository.

A browser-based Simulation Control Center is deferred until the configuration-driven simulator and the end-to-end measurement workflow are working. Later, a UI or API may manage scenarios, but it should use the same validated scenario model rather than introduce a second set of simulation rules.

### 11.4 Initial Geometry Limitations

The first version supports only a vertical cylinder with constant cross-section and a flat-bottom simplification. Horizontal cylinders and tanks with dished/sloped ends require a different height-to-volume relationship and are deferred. Real installations may also require calibration tables, dead-zone/offset handling, temperature compensation, and other instrument-specific configuration; these are not part of the first simulator model.

The first useful scenario set is:

1. **Normal/Idle:** level remains approximately stable.
2. **Filling:** volume increases at a configured rate.
3. **Draining:** volume decreases at a configured rate.
4. **Leakage:** volume decreases unexpectedly according to a configured leak rate.
5. **Sensor Failure:** the simulated device reports invalid or implausible measurements, depending on the scenario definition.
6. **Communication Loss:** the device stops sending readings while the backend eventually marks it offline.

Random variation may be added as bounded measurement noise, but random values must not replace the underlying scenario model. Tests must be able to use deterministic inputs.

## 12. MVP Scope

### 12.1 First End-to-End MVP

The first end-to-end version should prioritize proving the measurement chain is correct and explainable. Development begins with exactly one vertical cylindrical tank and one simulated radar device. Only after that single-tank flow is correct and covered by tests should the simulator and backend be expanded to multiple tanks. The first end-to-end flow is:

1. Create or load one demo vertical cylindrical tank and its radar-style device.
2. Start the Go simulator.
3. Simulate at least normal operation, filling, and draining, with the virtual radar reporting distance to the liquid surface.
4. Send telemetry to the Go backend.
5. Validate and persist readings in PostgreSQL.
6. Derive the current tank state and create at least one threshold alert.
7. Display the tank list, current state, recent history, and alert in the React dashboard.
8. Run the whole system locally using documented steps.

The initial end-to-end MVP is a local, single-operator application. User registration, login, and role management are deliberately excluded so that effort is spent first on the correctness of the physical tank model, radar-style distance readings, derived liquid height/fill percentage/volume, telemetry validation, persistence, and dashboard presentation.

### 12.2 Later MVP Enhancements

- Expand from one tank to a small multi-tank demonstration (initially 10 tanks, then 50–100 if stable and useful).
- Leakage and device-failure scenarios.
- Simulator control UI.
- Live dashboard updates.
- Authentication, login, and role-based permissions (required before public deployment, but intentionally deferred until the core monitoring workflow is complete).
- Multi-site support and richer filtering.
- Load testing with thousands of simulated devices.
- Cloud deployment and CI/CD.
- Metrics, dashboards, tracing, and alerting for the software platform itself.

## 13. Proposed Technology Direction

These are initial preferences, not irreversible decisions. They will be confirmed in the System Architecture document and ADRs.

| Area | Proposed technology | Reason |
|---|---|---|
| Backend | Go | Existing experience and target role |
| Simulator | Go | Reuse language knowledge; model concurrent device activity |
| Frontend | React + TypeScript | Widely used web UI ecosystem and useful full-stack exposure |
| Database | PostgreSQL | Relational integrity and time-stamped telemetry history |
| Initial device transport | HTTP/JSON | Simple, inspectable first integration |
| Initial live updates | Server-Sent Events (SSE) | One-way server-to-browser updates are sufficient initially |
| Local environment | Docker Compose | Reproducible local setup |
| Source control | Git + GitHub | Reviewable history and portfolio visibility |
| CI | GitHub Actions | Automated formatting, tests, and build checks |
| Cloud (later phase) | AWS | Demonstrate deployment and cloud fundamentals |
| AI development assistant | Claude Code | Codebase-aware assistance; all output reviewed and tested |

Redis, MQTT, Kafka, Kubernetes, Terraform, and other infrastructure tools are intentionally not mandatory in the first vertical slice. They may be introduced when a documented requirement justifies them.

## 14. Definition of Done for the First End-to-End MVP

The first end-to-end MVP is considered complete when:

- a developer can clone the repository and follow the documented local setup;
- the simulator can produce reproducible tank telemetry;
- automated tests verify the vertical-cylinder volume/height calculations, radar distance conversion, valid measurement boundaries, and derived fill percentage/volume;
- the backend receives and validates telemetry;
- readings and relevant alerts are persisted in PostgreSQL;
- the dashboard displays tank status, recent history, and alerts;
- automated tests cover the critical domain rules and telemetry ingestion behaviour;
- errors and invalid input are handled in a documented way;
- architecture and setup documentation match the actual implementation;
- the project can be demonstrated from a clean local environment.

## 15. Open Questions for Review

These questions must be answered before finalizing the detailed design. They are not blockers to drafting this document.

1. **Resolved — product direction:** OpsVision is intended to be adaptable across industrial environments. The first supported use case is liquid storage tank monitoring; an Alberta oilfield-style scenario may be used for the demonstration.
2. **Resolved — initial tank geometry:** The first supported geometry is a vertical cylinder with a constant internal cross-section and flat-bottom simplification. Horizontal cylinders and other complex geometries are deferred.
3. **Resolved — initial sensor principle and canonical measurement:** The first simulated sensor is a top-mounted, non-contact radar level transmitter. The simulator publishes distance to the liquid surface in millimetres (`distance_mm`); the backend derives liquid height, fill percentage, and estimated volume from the sensor installation reference height and tank geometry. This is the chosen MVP telemetry contract, not a claim that all real radar instruments expose only distance.
4. **Resolved — initial access model:** The local prototype will have one assumed operator and no registration/login. Authentication and authorization are deferred until the core monitoring workflow is complete, and are required before public deployment exposes protected data or administrative functions.
5. **Resolved — simulator configuration:** The initial simulator is configured through a local configuration file. A browser-based Simulation Control Center is deferred until the configuration-driven simulator and end-to-end measurement workflow are working. File format and schema details will be chosen during technical design.
6. **Resolved — initial alert thresholds:** Each tank has configurable thresholds. Demonstration defaults are Warning at 80% and Critical at 95%; these are not universal industrial limits.
7. **Resolved — initial demonstration size:** Start with one tank and one simulated radar device. Expand to 10 tanks only after the single-tank path is correct; then consider 50–100 tanks. 5,000 simulated devices remain a later load-test target.
8. **Resolved — tank and sensor lifecycle:** Tank geometry is immutable during normal operation. Replacing the physical tank means retiring the old Tank record and creating a new Tank identity, preserving the old tank's history. Replacing only the radar means retiring the old Sensor record and associating a new Sensor/installation with the existing Tank. Corrections to incorrectly entered geometry require an audited correction process. Sensor installation/reference-height calibration belongs to the Sensor installation, not intrinsic Tank geometry.
9. **Resolved — independent Tank and Sensor states:** Tank operational status (`active`, `maintenance`, `decommissioned`) is independent of Sensor lifecycle status (`active`, `disabled`, `retired`) and derived connectivity (`online`, `stale`, `offline`). During Tank maintenance, valid readings may continue to be accepted if the Sensor remains enabled; intentionally disabled Sensors must not trigger missing-telemetry alerts. Decommissioned Tanks remain available for historical traceability. Exact maintenance simulation rules and handling of late telemetry after decommissioning remain detailed-design items.
10. **Resolved — radar replacement does not change Tank status:** Replacing only a Sensor does not automatically place its associated Tank into `maintenance`. The Tank remains `active` unless the physical Tank itself is taken out of operation. The old Sensor is disabled/retired as appropriate, its installation record is closed with a removal timestamp, and a new Sensor plus a new installation record is created for the same Tank. Historical measurements remain linked to the installation under which they were captured. Sensor replacement and Tank maintenance are separate operational events.
11. **Resolved — Sensor lifecycle and connectivity are independent:** Sensor lifecycle values are `active`, `disabled`, and `retired`. Connectivity is derived independently as `unknown`, `online`, `stale`, `offline`, or `not_monitored` when the Sensor is intentionally disabled/retired. An active Sensor that loses its network connection remains lifecycle `active`; only connectivity changes. Initial simulator defaults are a 5-second measurement interval, `stale` after 15 seconds, and `offline` after 60 seconds without a valid live measurement. These thresholds are configurable demo defaults, not industrial standards. A parseable, recent telemetry envelope from a known active installation counts as live contact even if its distance reading later fails domain/physical validation; such a Sensor may be `online` while its Measurement is `invalid` or `suspect`. Malformed/unparseable messages and messages that cannot be associated with a known active installation do not count as contact. Replayed/backfilled historical measurements must not by themselves restore `online` status; freshness is based on the event measurement/activity time, with timestamp sanity checks, not merely backend receipt time.
12. **Resolved — Measurement and current state are distinct:** Measurement History retains the sequence of readings; Current Tank State represents the newest eligible valid reading. The dashboard must not use the last message received as a proxy for the newest measurement. Delayed/replayed measurements may be added to history but must not roll back the current state. In the MVP, Current Tank State may be derived by querying the latest eligible valid measurement; a separately persisted/materialized projection may be introduced if measured performance justifies it.
13. **Resolved — Preserve invalid readings for diagnostics:** After an incoming message passes basic envelope/identity parsing, preserve the raw reading even if domain validation later determines it is invalid. Store a validation outcome and reason. An invalid reading must not update Current Tank State and should produce a diagnostic/alert according to severity. Duplicate `event_id` deliveries are idempotently recognized rather than stored as duplicate measurements. Handling of malformed messages that cannot be parsed or associated with a known installation will be specified in the ingestion/API design (for example, a rejected-message record or structured log).
14. **Resolved — Measurement stores source and calculation snapshot:** A measurement record will preserve the source radar reading (including `distance_mm`, measurement timestamp, event identity, installation identity, and source sequence where available) together with the backend's derived values (`liquid_level_mm`, `fill_percentage`, `volume_liters`) and a calculation/version reference. This preserves how a reading was interpreted at the time. Derived values are populated only when the reading can be calculated; invalid readings retain the raw input and validation details without becoming current state.
15. **Resolved — Out-of-order events do not roll back current state:** All non-duplicate readings associated with a known installation are retained for history, including valid late-arriving readings. Current Tank State is updated only from an eligible, valid reading that is newer than the currently applied reading for the active installation. The MVP simulator will provide a monotonically increasing `sequence_number` per SensorInstallation; `measured_at` and `received_at` are also stored for freshness checks and diagnostics. Readings from a retired/closed installation may be retained as history if they were measured during that installation's valid period, but must not replace the current reading from a newer active installation.
16. **Proposed — Validation classification:** Use `VALID`, `SUSPECT`, and `INVALID` as initial validation outcomes. Exact validation rules and the treatment of `SUSPECT` readings (whether they can update current state, or require confirmation) remain to be specified during Measurement and telemetry-ingestion design. Clearly impossible readings (for example, calculated liquid height exceeding tank geometry) are retained as `INVALID`, recorded with a reason, and excluded from Current Tank State.
17. **Proposed — Rate-of-change anomaly detection and dashboard visibility:** A measurement that is physically within tank limits but changes faster than configured operating limits allow (for example, a sudden jump from 70% to 93% within five seconds) should be preserved and surfaced to the operator as `SUSPECT`, not silently discarded or treated as unquestionably valid. The dashboard should show the latest reported value with a clear suspicion/anomaly indicator while also retaining the last confirmed/eligible value for context. The rate-of-change rule must use configured tank/site limits (such as maximum inflow/outflow rates), elapsed measurement time, geometry, and measurement tolerance. Such thresholds are configuration assumptions, not universal industrial limits. Exact current-state update/confirmation policy remains open for detailed design.

## 16. Change Control

- Product-scope changes must be reflected in this document.
- Architecture choices belong in `SYSTEM_ARCHITECTURE.md` and/or an ADR.
- Current implementation progress belongs in `PROJECT_STATUS.md`.
- Claude Code operating instructions belong in `CLAUDE.md`.
- Documentation must be updated in the same change set as the code or requirement change it describes, where practical.

## 17. Revision History

| Version | Date | Changes |
|---|---|---|
| 0.1 | 2026-12-02 | Initial draft based on project planning discussions. |
| 0.2 | 2026-12-02 | Agreed on a broader industrial monitoring product direction. Liquid storage tanks remain the first supported use case; Alberta oilfield-style operations may be used as the demonstration scenario. |
| 0.3 | 2026-12-02 | Selected a vertical cylindrical tank as the first geometry and a top-mounted radar level transmitter as the simulated sensor. The canonical MVP telemetry value is distance to the liquid surface in millimetres; the backend derives height, fill percentage, and estimated volume. |
| 0.4 | 2026-12-02 | Agreed on a local single-operator prototype without registration/login. Authentication and role management are deferred until after the core measurement and monitoring workflow, but are required before public deployment exposing protected data or administrative functions. Clarified that measurement correctness is the primary MVP priority. |
| 0.5 | 2026-12-03 | Agreed to configure the initial Go simulator through a local configuration file. The browser-based simulation control UI is deferred until after the core measurement workflow is working. The configuration format and schema remain to be selected during technical design. |
| 0.6 | 2026-12-03 | Agreed on configurable per-tank alert thresholds with demonstration defaults of Warning 80% and Critical 95%. Agreed to begin implementation and validation with one tank and one simulated radar device, then expand to 10 and later 50–100 tanks after the single-tank flow is correct. Clarified that 5,000 devices are a later load-test target, not an initial implementation requirement. |
| 0.7 | 2026-12-03 | Clarified Tank and Sensor lifecycles: tank geometry is immutable during normal operation; physical tank replacement creates a new Tank identity while preserving the old record and history; radar replacement creates a new Sensor installation associated with the existing Tank. Sensor reference-height calibration belongs to the Sensor installation. Geometry corrections require an audited process. |
| 0.8 | 2026-12-03 | Clarified independent Tank operational status, Sensor lifecycle status, and derived Sensor connectivity. Defined expected telemetry behaviour during maintenance and retained historical traceability for decommissioned Tanks. |
| 0.9 | 2026-12-03 | Confirmed that replacing a radar alone does not change the Tank operational status. Sensor replacement is handled through the Sensor lifecycle and a new SensorInstallation record; the existing Tank and its history remain unchanged. |
| 1.0 | 2026-12-03 | Confirmed that Sensor lifecycle (`active`, `disabled`, `retired`) is independent of derived connectivity (`unknown`, `online`, `stale`, `offline`, or `not_monitored`). An active Sensor remains active when connectivity is lost. Added configurable demo freshness defaults and clarified that replayed historical messages must not make a Sensor appear online. Clarified that Measurement History is separate from Current Tank State and delayed messages must not roll back current state. |
| 1.1 | 2026-12-04 | Expanded Measurement requirements: preserve invalid raw readings with validation reasons; separate historical measurements from the current-state projection; retain source and derived calculation snapshots; make duplicate delivery idempotent; prevent out-of-order or retired-installation readings from rolling back the current state. Exact `SUSPECT` handling remains proposed for detailed design. |
| 1.2 | 2026-12-04 | Added a proposed rule for rate-of-change anomaly detection: physically possible but implausibly rapid changes (for example, 70% to 93% in five seconds) are retained and shown to operators as suspect, with the last confirmed value available for context. Detection depends on configured operating-rate limits, elapsed time, geometry, and measurement tolerance; exact current-state policy remains open. |
| 1.3 | 2026-12-04 | Clarified that Sensor connectivity is independent of Measurement quality: a Sensor can be ONLINE while emitting SUSPECT or INVALID domain readings, provided fresh, parseable live telemetry is received from a known active installation. |
| 1.4 | 2026-12-04 | Defined the Alert lifecycle direction: acknowledgement is separate from resolution; resolution policy depends on alert type and may be automatic after monitored recovery criteria or manual when human inspection/confirmation is required. Added alert-episode deduplication and audit requirements; exact recovery/hysteresis and escalation rules remain for detailed design. |
