# Read-only vehicle session checklist

Use only when the user has explicitly authorized a vehicle session in the active task. Historical checks do not authorize a new connection. This checklist is for validating a particular executable and adapter; record the app version and executable SHA-256.

1. Park safely, select P, apply the parking brake, and follow the vehicle and adapter instructions. Keep GTS+ and other diagnostic programs closed while the app owns the VCI.
2. Confirm the manually selected profile and adapter/driver identity. Run Probe; remember it tests only driver open/version.
3. Start with supported standard OBD-II Mode 01 PIDs. Confirm the PID bitmap, show units/source/time, keep request pacing bounded, and stop on timeout or disconnect. Do not auto-retry through another driver.
4. Save a local session record. Review the generated report and redact VIN and local paths before sharing.
5. Disconnect cleanly before opening GTS+. Run Health Check and save exports separately. Compare its observed ECU status with app records by timestamp and source.
6. Only test a Toyota route when it has exact-profile scope and independent support. Read one allowlisted item at a time. Never probe unknown DID ranges.

Do not clear DTCs, run Active Tests, use Security Access, code/program ECUs, or change settings/calibrations. Engine DID `0x1BDD` remains excluded from automatic polling.
