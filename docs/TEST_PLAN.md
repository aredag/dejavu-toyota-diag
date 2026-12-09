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

## Current 0.17.5-dev1 evidence

For 0.17.5-dev1, `go test ./...`, `go vet ./...`, API smoke, Edge smoke in English/Russian, and the rendered locale audit passed; the locale audit covered 3,115 values across 32 screens. Synthetic parser vectors cover bitmap, VIN, CALID, and CVN response parsing, and worker x86/x64 plus the Portable EXE were rebuilt. GTSE membership is skipped when no local archive is present. J2534 DLL fixture tests require the unavailable `smoke_worker.ps1` fixture builder. These checks do not verify physical Mode 09 support; no vehicle, live VCI, GTS+ session, or proprietary factory archive is used.

## Localization follow-up

The Edge smoke suite verifies English/Russian translations for the Mode 09 consent dialog, exit confirmation, and its tooltip. The rendered-copy collector captures both locales and common `title`, `placeholder`, and `aria-label` values; the locale audit rejects Russian text left in English screens.

## Current 0.21.0-dev2 validation

The one-shot OBD-II Health Check compiles into both Windows worker architectures and the Portable app. `go test ./...`, `go vet ./...`, API smoke, and Edge smoke pass on 0.21.0-dev2. The full rendered locale collector exceeded the available run window; the localization audit was not rerun on this binary. Checks use synthetic fixtures; they do not validate J2534 hardware or a vehicle. No vehicle or VCI was connected.

Archive correlation for the current development pass found 32 local GTSE archives and 36 unique records (7 HealthCheck, 3 CANBusCheck, 26 DataList), with no parse errors. The imported records associate all 23 current route-table ECU names/logical IDs. This is an offline import/correlation result only: the archives are local and excluded from Git/Portable, raw GTSR files were not found in that local GTS+ tree, and no live hardware check was performed.


## Current 0.17.9-dev1 localization evidence

Edge smoke covers specific Engine and ECU search hints, native dialogs, and language switching. The collector checks all 3,030 visible hover targets in both locales. The audit verifies 163 explicit locale keys, requires every observed stable-ID hint in every indexed locale, and rejects Russian or generic fallback text in English. Go test/vet, API smoke, Edge smoke, and localization audit pass. No vehicle or adapter was connected.

## Previous 0.17.8-dev1 localization evidence

Edge smoke covers the Engine card hover, native dialog localization, and language switching. The copy collector captured 11,773 values across 3,096 screen/control captures, including 3,030 hover targets across all visible buttons, inputs, selects, and disclosures in both locales; audit found no Russian text in English and verified 10 explicit locale keys across all indexed packs. Go test/vet, API smoke, and Edge smoke pass. English fallbacks remain generic for legacy hints without a specific translation. No vehicle or adapter was connected.

## Previous 0.17.7-dev1 localization evidence

Edge smoke verifies the delayed Engine ECU card hover tooltip in English and Russian, including language changes while the tooltip is visible. API smoke and Go test/vet passed. The rendered UI audit captured 8,746 values across 70 locale/screen pairs, including the Engine card and hovered controls; no Russian remains on English screens. No vehicle or VCI was used.

## Previous 0.17.6-dev1 localization evidence

Edge smoke passed for English and Russian Mode 09/exit confirmations and tooltip text. The rendered UI audit captured 6,269 text/attribute values across 64 locale/screen pairs; it found no Russian text on English screens and verified both dictionaries contain all native-dialog keys. API smoke passed. No live vehicle or VCI was used.
