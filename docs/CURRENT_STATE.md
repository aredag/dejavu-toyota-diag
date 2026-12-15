# Current application state

**0.21.0-dev4:** Connection Manager displays the active standard OBD-II values with timestamps. Readings older than 15 seconds are marked stale. Toyota hybrid measurements remain archive-only until verified live definitions are available.

**0.21.0-dev3:** Health Check validates the Mode 01 PID echo and CAN DTC count. Mode 01 follows advertised support pages and captures other advertised PIDs once as raw data. The local `scripts/export_gtse_inventory.py` exports archive-only signal metadata with SHA-256 provenance. Private archives and exports are not bundled. Physical validation of this build remains pending.

**Source repository:** `main`, release documentation for 0.21.0-dev2. **Checked:** 2026-12-09. Standard live OBD-II Mode 01 polling covers an expanded explicit decode set when ECU 0x7E8 advertises each PID; a separate one-shot standard OBD-II Health Check reads Mode 01 readiness, bounded Mode 02 freeze-frame data, Modes 03/07/0A DTCs, and raw Mode 06 results from 0x7E8; it remains generic powertrain/emissions data and does not provide all-ECU Toyota hybrid coverage. Toyota Live now scans all 23 curated GTSR catalog routes sequentially with read-only F181 identification; this detects responses only on those candidate routes and does not poll HV Battery or Motor Generator measurement DIDs yet. Toyota Live now keeps one J2534 channel open for the catalog scan, retries a timeout once on that channel, and continues through route-local errors. USB/Bluetooth connection type can be manually labelled and is saved with each session; it is not auto-detected by J2534. The Engine ECU card delayed hover tooltip uses locale dictionaries and refreshes when language changes. Hover hints across visible controls are audited in both languages; stable-ID controls use specific translations in both English and Russian; only controls without a known help key use contextual fallbacks. Locale packs are indexed and stable namespaced keys are supported alongside legacy keys. The public Git Portable folder is the sole active build location; the retired standalone v0.9 Portable tree has been removed.

## Implemented in public source / 0.21.0-dev2

- Go desktop app with embedded HTML/CSS/JS, local loopback JSON API, and separate J2534 x86/x64 workers.
- Toyota Live scans all 23 catalog routes over one persistent J2534 channel. Each route gets a read-only F181 request and one same-channel retry after timeout; route-local errors are recorded and skipped, while actual VCI disconnect or filter-cleanup failure stops the scan. See [AUTO_DISCOVERY.md](AUTO_DISCOVERY.md). HV Battery/Motor Generator measurement DIDs are not yet polled.
- Settings lets the user label the PC-to-VCI connection as USB, Bluetooth, or unspecified. The label is manual metadata, appears in Live status and local reports, and does not affect driver or request behavior.
- Real-time standard OBD-II Mode 01 through registered J2534 drivers, polling advertised PID 01–11, 0C–11, and 1F from ECU 0x7E8; support and refresh cadence depend on the adapter, vehicle response, and advertised bitmap. See [OBDII.md](OBDII.md).
- One-shot OBD-II Health Check: Mode 01 readiness/MIL, supported bounded Mode 02 freeze-frame samples, stored/pending/permanent DTC reads in Modes 03/07/0A, and raw Mode 06 from ECU 0x7E8. No DTC clearing or Toyota all-ECU enumeration. See [OBDII.md](OBDII.md).
- Explicit opt-in OBD-II Mode 09 PID 00/02/04/06 candidate identification through J2534; full VIN is private-local only and masked in UI/API/events, with no session recording or automatic profile change. Physical behavior is not verified.
- Offline GTSE/GTSR inspection, replay, bounded ISO-TP trace analysis, candidate-only OBDb-compatible signal import, and synthetic fixtures.
- ECU route cards are available without a Health Check and are explicitly catalog/reference entries until backed by actual responses. Where an imported local GTSE Data List exists, cards mark its presence as local archive evidence; archived signal definitions do not authorize live polling.
- Toyota-specific route reads require the exact manually selected FAW China Corolla Cross Hybrid 2026 / MXGH10L-BHXJBC / M20G-FXS profile. Other profiles retain reference cards but cannot start those reads.
- Integration registry and English/Russian UI selection in Settings; custom Engine ECU hover help is localized and re-translated immediately when the language changes. Additional packs are discovered through the locale index, with stable namespaced keys for new translations and legacy phrase keys retained during migration.
- Manual active vehicle profile editor in Settings; VIN and adapter fields are preserved and not writable through this form.
- Sidebar identity label distinguishes a manual target-profile selection from an unidentified vehicle; no vehicle identification is claimed.
- No code clearing, Security Access, Active Tests, programming, coding, or calibration changes. The new OBD-II Health Check reads but never clears DTCs.

## Machine evidence, kept separate from current-build validation

Historical user reports state that eight engine parameters were read via Autel using standard OBD-II Mode 01. Prior GTS+ Health Check reports showed Engine `Com`, `DTC 0`; a later separate Engine menu attempt timed out. Saved GTSE records include HV Battery data and a short Motor Generator record. The exact EXE version for the eight-parameter check was not identified, so these results do not certify the current public 0.21.0-dev2 EXE. See [VEHICLE_VALIDATION.md](VEHICLE_VALIDATION.md).

## Research status and next work

The 57-source audit is in [RESEARCH_SOURCES.md](RESEARCH_SOURCES.md). Third-party Toyota signal data remains candidate-only unless exact market/model applicability is demonstrated. Toyota CLI is not bundled in this public source line because redistribution permission was not verified. No live vehicle or physical adapter test was performed for 0.21.0-dev2. See [AUTO_DISCOVERY.md](AUTO_DISCOVERY.md) for existing discovery boundaries and safe automation stages.

The profile editor is the first profile-management increment, not a multi-profile/evidence ledger. Next priorities: explicit multi-profile/evidence management; privacy-safe report bundle with VIN redaction; robust live OBD-II session UX and logging; isolated ELM simulator then separately validated transport; import-only DTC and DBC/ARXML catalogs with per-record provenance; stable localization IDs and incremental UI/API modularization. See [ROADMAP.md](ROADMAP.md).\n
