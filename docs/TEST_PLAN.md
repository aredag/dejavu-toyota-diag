# Verification plan

## Offline/source checks

- `go test ./...` and `go vet ./...` for Go changes.
- API and Edge UI smoke tests for the affected flows, including both locales.
- Validate ISO-TP assembly and malformed/incomplete traces on synthetic vectors.
- Import/replay fixtures for GTSE, GTSR, DDB, Health Check, cumulative exports, and partial JSONL.
- x86/x64 worker fixtures for Probe, timeout, disconnect, malformed replies, and cancellation.
- Verify one Portable executable, manifest checksums, and absence of local archives, VINs, DLLs, and backups from Git.

These fixtures prove behavior against synthetic inputs only. They do not prove support for a physical scanner, vehicle, ECU, or GTS+ live session.

## Vehicle validation (separate authorization required)

For a later explicitly authorized session, record exact app version/hash, adapter and driver versions, selected profile, vehicle state, and each requested service/PID. Begin with supported read-only Mode 01, save a local trace, then perform a separate GTS+ Health Check after disconnecting. Do not automatically scan unknown Toyota DIDs or use write/service functions. See [session checklist](FIRST_VEHICLE_SESSION.md) and [historical evidence](VEHICLE_VALIDATION.md).

## Current 0.17.2-dev1 evidence

The recorded current-build checks are Go tests/vet, API smoke, Edge smoke, locale rendered-copy audit, and synthetic worker fixtures. No physical vehicle, live VCI, or GTS+ session was used during that release validation.
