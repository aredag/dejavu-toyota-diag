# dejavu-toyota-diag

An offline-first diagnostic and trace-analysis tool for Toyota vehicles, with a focus on the FAW Toyota Corolla Cross Hybrid. It supports standard OBD-II Mode 01 through an installed J2534 driver and includes tools for saved GTS+, GTSR, J2534, UDS, ISO-TP, and CAN data.

**Author:** Andrei Cravtov (`aredag`)

The interface starts in English. Use **Settings → Interface language** to switch to Russian. Language packs are separate JSON files, so more languages can be added without changing diagnostic code.

## Download and run

On GitHub, choose **Code → Download ZIP**, extract the folder, and run `Portable/MyToyotaDiagnostics.exe` on 64-bit Windows. The Portable folder is included for convenience. It contains no vehicle recordings or personal diagnostic history.

The application is local-first. It starts a loopback-only web interface and stores recordings and settings beside the executable. Keep the Portable folder writable and back up recordings before moving or replacing it.

## Screenshots

The screenshots below were captured from the current Portable executable with a clean temporary profile and no VIN or personal recordings. The ECU cards are explicitly shown as an offline catalog; they are not live ECU responses.

**Overview**

![MyToyotaDiagnostics overview screen](docs/screenshots/overview.png)

**ECU catalog and evidence panel**

![ECU cards marked as offline catalog entries](docs/screenshots/ecu-catalog.png)

## OBD-II and adapter support

The application implements standard OBD-II Mode 01: it checks the supported-PID bitmap and reads the supported engine parameters through a registered J2534 interface. The app includes its own x86 and x64 J2534 worker processes; the matching vehicle-interface driver still has to be installed and registered in Windows.

| Interface or scanner | What is needed | Status |
| --- | --- | --- |
| J2534 VCI | A vendor driver registered under J2534 04.04; install the manufacturer's official package | Standard OBD-II Mode 01 is implemented. Adapter and vehicle compatibility depend on the installed driver and have not been claimed without a test. |
| Autel J2534 | Install the official Autel driver/software. Vendor DLLs are not bundled. | The application can discover registered x86/x64 drivers and perform a read-only Probe. |
| Generic ELM327 serial, Bluetooth, or Wi-Fi | A dedicated ELM327 transport backend is still required | Not currently supported directly. A generic OBD-II label alone does not make a scanner compatible. |
| D-PDU API | A compatible provider, documented ABI, and a tested backend are required | Research only; no D-PDU hardware compatibility is claimed. |
| Toyota CLI catalog | Upstream redistribution permission, the matching catalog, and helper are required for a rebuilt package | Not included because the reviewed upstream revision had no license file. The in-app catalog is unavailable in this public build; restoring it requires documented redistribution rights and a new build. |

Automatic driver selection and sequential fallback are limited to opening a registered J2534 VCI and reading its version. The app does not blindly resend an ECU request through another driver. A successful Probe does not prove that a vehicle protocol works.

Historical checks on the target vehicle are documented separately: eight standard Mode 01 engine parameters were reported read through Autel, and GTS+ Health Check reports showed Engine communication with `DTC 0`. A later separate Engine request timed out. These earlier checks do not certify the current executable or every ECU; see [vehicle validation](docs/VEHICLE_VALIDATION.md).

## Included tools

- Standard OBD-II Mode 01 reading through the J2534 worker.
- Import and review of saved GTS+, GTSE, GTSR, DDB, and J2534 files.
- UDS SID, DID, and NRC inspection; offline ISO-TP multi-frame reassembly from explicitly labelled saved CAN frames.
- Candidate signal catalog import for CSV and OBDb v3 JSON, preserving source, revision, and license metadata.
- Replay, history, report export, synthetic scenarios, and adapter capability information.
- An offline ECU board seeded from the included route evidence catalog; a clean Portable install shows 23 reference cards with unknown Health Check status until a report is imported. Toyota-specific route reads are gated to the exact manually selected FAW China 2026 profile.
- An **Integrations** screen that records each tool's source, revision, license, operating mode, diagnostic value, and limits. Toyota CLI is listed as research only until redistribution terms are verifiable.
- A manual vehicle profile editor in Settings for different makes, models, years, engine codes, and markets. It does not infer a vehicle from VIN or edit local VIN/adapter fields. Toyota-specific routes remain gated to the exact target profile.
- English and Russian interface packs, stored separately from application logic.

See [docs/INTEGRATIONS.md](docs/INTEGRATIONS.md) for the integration lifecycle and safety contract.

Imported signal definitions remain unverified candidates. Data from another market or model does not become a confirmed signal for a FAW China vehicle. The engine DID `0x1BDD` is excluded from automatic polling.

## Safety and limits

The public build is read-only. It does not provide ECU writing, Security Access, DTC clearing, Active Tests, programming, or calibration changes. The Toyota catalog, when separately licensed data is available, is offline reference material and does not expand the live-read allowlist.

For a new adapter or repeat session, keep the vehicle parked, follow the ignition and adapter instructions, and review the installed J2534 driver. Start with Probe; then use standard OBD-II and confirm the supported-PID bitmap before interpreting readings. Historical on-car reports are summarized in `docs/VEHICLE_VALIDATION.md`; never treat a simulator or saved recording as a live result.

## Build and checks

Requirements: Go 1.23 or later and Windows for the Portable executable. From `src/`:

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags "-s -w -H windowsgui" -o ..\Portable\MyToyotaDiagnostics.exe .\cmd\app
```

The UI and protocol smoke checks use synthetic fixtures. They do not contact a car or claim hardware compatibility.

## Project layout

- `src/cmd/app/` — Go application, embedded interface, localization, and app-owned J2534 workers.
- `src/cmd/worker/` — worker source for the supported J2534 process architectures.
- `src/internal/` — protocol and application support code.
- `src/cmd/app/locales/` — interface dictionaries and the language index. Add a JSON dictionary and an entry to `index.json` to extend the language list.
- `Portable/` — downloadable Windows app and empty first-run data folders.
- `docs/CURRENT_STATE.md`, `docs/ROADMAP.md`, `docs/APP_AUDIT.md` — current implementation and priorities.
- `docs/AUTO_DISCOVERY.md` — current vehicle/ECU discovery and safe automation roadmap.
- `docs/OBDII.md`, `docs/TOYOTA_CATALOG.md`, `docs/DPDU.md`, `docs/VEHICLE_VALIDATION.md` — supported paths, applicability, and evidence limits.
- `docs/J2534.md`, `docs/GTS_INTEGRATION.md`, `docs/FIRST_VEHICLE_SESSION.md`, `docs/TEST_PLAN.md` — adapter boundary, safe session procedure, and verification scope.
- `docs/RESEARCH_SOURCES.md`, `docs/INTEGRATIONS.md`, `docs/SAFETY.md` — source review, integration lifecycle, and safety boundary.
- `docs/LOCALIZATION.md` — how to extend and audit interface translations.

## License and third-party components

The application is licensed under MIT; see [LICENSE](LICENSE). Vendor drivers and DLLs are not included. Third-party data or tools are distributed only when their license allows it; see the adapter and catalog notes above.
