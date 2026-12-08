# Architecture

The Windows application is a Go HTTP server bound to IPv4 loopback with an embedded HTML, CSS, and JavaScript interface. It uses separate worker processes for x86 and x64 J2534 drivers. The worker architecture is selected from the registered driver's PE architecture; arbitrary DLL paths are not loaded.

The interface has three main layers:

1. Embedded page and screen modules in `src/cmd/app/`.
2. Local JSON APIs for saved files, replay, catalog import, protocol inspection, settings, and guarded J2534 operations.
3. Isolated J2534 workers that report results to the application over JSONL.

Localization is an interface layer over rendered text and accessible labels. Locale files do not alter protocol state, request payloads, vehicle evidence, or adapter selection. `api/ui-layout` stores the chosen locale and sidebar layout in the user's data directory.

The Portable release ships the application executable and empty data directories. Vehicle archives and driver DLLs are supplied or installed separately by the user.

Live values, imported archives, route catalog entries, and simulation results must keep distinct evidence labels. Historical target-car checks are summarized in `VEHICLE_VALIDATION.md`; they must not silently become claims about a different application build or adapter.
