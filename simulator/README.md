# Device Simulator

Planned as a separate Go executable. It will model a vertical cylindrical tank and a top-mounted radar transmitter, then publish deterministic HTTP/JSON telemetry to the backend.

The simulator's internal true liquid volume is simulation state only; it must not be sent to the backend as a hidden answer.
