# ADR-0003: Use a Vertical Cylinder for the First Tank Geometry

- **Status:** Accepted
- **Date:** 2026-12-05

## Context

The first MVP needs a realistic but tractable physical model for a liquid storage tank. Different tank geometries require different level-to-volume calculations and may need calibration tables.

## Decision

The first modeled tank is a vertical cylinder with constant internal cross-section and a flat bottom. The simulator maintains the modeled liquid volume/level. The virtual radar reports distance from its configured measurement reference point to the liquid surface. The backend derives liquid height, fill percentage, and volume from the reported distance, installation reference height, and tank geometry.

## Consequences

- The initial volume calculation is deterministic and straightforward.
- The domain model can later add horizontal cylinders and other geometries behind explicit geometry-specific rules.
- This simplified geometry is not a complete representation of all industrial tanks and is not intended for safety-critical calculations.
