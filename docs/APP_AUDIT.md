# Application audit and improvement plan

**Reviewed:** 2026-12-09 against the Go source, embedded UI, Portable package, current docs, and offline smoke fixtures. This is a code and fixture review; no physical vehicle, adapter DLL, GTS+ session, or proprietary factory archive was used.

The 0.17.4-dev1 follow-up labels non-target profiles as unidentified, labels the exact FAW profile as manual/unverified, and documents safe vehicle/ECU discovery stages. It does not add profile history, VIN decoding, or new live route permissions. Go tests/vet, API and Edge smoke, and rendered locale coverage passed. Local GTSE membership and x86/x64 native fixture runs were unavailable because the archive and fixture builder are absent; see `TEST_PLAN.md`.

Historical on-car checks reported in prior chats are now recorded separately in `VEHICLE_VALIDATION.md`. They do not count as hardware validation of the current 0.17.4-dev1 build.

## Current shape

The project is a single-user Windows Go application with a loopback HTTP API and embedded HTML/CSS/JS. J2534 calls run in separate x86/x64 workers. Offline imports, replay, ISO-TP parsing, OBDb signal candidate import, diagnostic exports, settings, and an integration registry are already represented in the app. Portable ships one executable; runtime records and private vehicle data are excluded from source control and its release manifest.

## Findings

| Priority | Finding | Evidence / impact | Decision |
|---|---|---|---|
| P0 closed in 0.17.2 | Static FAW ECU routes could be exposed to a manually selected different profile. | Exact target profile match now gates Toyota and ECU direct reads; mismatched profiles retain generic OBD-II and show reference-only routes. API, UI, and worker fixtures exercise the boundary. | Keep the gate centralized and add profile scope metadata to future routes. Never infer applicability from model name alone. |
| P1 | Vehicle identity is a single manually maintained profile. | No VIN decode or evidence-backed automatic model recognition exists. A profile can be stale or wrong. A single active profile can now be edited manually in Settings, but there is still no profile history or evidence ledger. | Expand the new single-profile editor into explicit multi-profile management and evidence capture (archive/import/confirmed-on-vehicle/simulation/hypothesis); present inferred data as candidates and require user selection. |
| P1 | Localization keys are derived from Russian source strings and DOM text observation. | This makes source wording the translation identifier and can cause fragile updates or timing-sensitive coverage. Current visible English audit passes, but architecture makes broad translation harder. | Move gradually to stable message IDs in screen modules; retain locale JSON and add a rendered-string audit as a release gate. |
| P1 | UI and API orchestration are concentrated in large source files. | `index.html` and `main.go` host many screens/routes and share implicit conventions. This increases regression risk and makes ownership boundaries unclear. | Extract screen modules and API route groups incrementally behind existing interfaces. Do not rewrite the working UI or server wholesale. |
| P1 | Generic ELM327 transport coverage is weaker than protocol breadth. | Generic OBD-II is available through existing adapter workers, but a dedicated ELM serial/Bluetooth/Wi-Fi path is not proven by current fixtures. | Add an explicit transport interface and an offline ELM protocol simulator first; later validate actual adapters separately. Do not advertise universal scanner support without device evidence. |
| P1 | Import/export workflows need a unified evidence envelope. | Several format-specific imports/exports already exist; separate screens can make source, license, applicability, and verification status easy to lose during handoff. | Standardize report metadata: source URL/revision/license, profile scope, evidence class, timestamp, privacy/redaction state, and parser version. Preserve existing formats and add a unified bundle only where consumers need it. |
| P2 | DTC and CAN database growth needs per-record provenance and offline boundaries. | DTC and DBC/ARXML sources vary by license and vehicle applicability; external sources do not establish FAW fitment. | Build import-only, local catalogs with record provenance and candidate status. Keep decoding formulas declarative and bounded; never execute imported code. |
| P2 | Integration registry is a useful start, but adoption decisions must stay reviewable. | Registry now lists source/license/mode/value/limits; source-by-source evidence is documented in `RESEARCH_SOURCES.md`. | Keep a small adapter contract: source manifest, capabilities, offline test vectors, explicit risk class, and a user-visible screen/export. Reject dependencies that only duplicate existing functionality. |

## Consolidation opportunities

1. Use one shared evidence/status model across ECU cards, signals, DTCs, replay, and exports: `local archive`, `confirmed on vehicle`, `simulated`, `hypothesis`, `unverified`.
2. Keep transport adapters separate from protocol parsers: J2534 x86/x64 workers, future ELM transports, ISO-TP, UDS, and OBD-II should share typed request/result contracts without sharing live permissions.
3. Reuse the existing integration registry and source manifest for imported catalogs instead of adding per-source hard-coded screens.
4. Consolidate export metadata and privacy defaults while preserving established GTSE/GTSR/DDB and replay formats.
5. Keep replay and simulation data stores isolated from live-session history and label every generated result `SIMULATION`.

## Recommended sequence

1. **Done:** restore ECU cards when no Health Check is loaded; expose the Integration registry; gate target-only ECU routes on the exact manually selected FAW profile.
2. **Next:** add a profile/evidence manager with explicit selection and safe import provenance; retain a non-target profile test fixture.
3. **Next:** define a versioned evidence envelope and privacy-safe diagnostic bundle export; default to VIN redaction.
4. **Next:** add an app-owned ELM327 simulator with deterministic request/response vectors, then a separately selectable read-only transport after tests and device evidence.
5. **Later:** import-only DTC/DBC/ARXML catalogs with record-level attribution; evaluate external format libraries independently for license, size, maintenance, and parser safety.
6. **Later:** migrate localization keys to stable IDs and split large UI/API files without changing user behavior.

## Safety and scope limits

No source audit result expands the direct-read allowlist. Engine DID `0x1BDD` remains excluded from auto-poll. Toyota CLI is not redistributed or invoked: the inspected upstream repository has no license grant in its tree and documents a newer Go toolchain plus commands outside the current read-only scope. DLLs remain external vendor components; redistribution rights and architecture compatibility must be established per vendor. No hardware compatibility is claimed from offline tests.

## Verification recorded for 0.17.2-dev1

- `go test ./...` and `go vet ./...` passed.
- API smoke passed including ISO-TP, 23 offline ECU cards, integration registry, and mismatch-profile direct-read rejection.
- Edge smoke passed including EN/RU selection, target profile control visibility, mismatched profile reference-only state, and integration screen.
- Rendered English UI copy audit passed: 3,096 rendered values across 32 screens, no missing English strings.
- These checks use synthetic/offline fixtures only; no vehicle, live network, J2534 device, GTS+ or proprietary factory archive was exercised.
