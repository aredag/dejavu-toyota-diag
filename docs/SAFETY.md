# Safety boundary

- Standard OBD-II Mode 01 is the supported live diagnostic path. It checks the reported PID bitmap and reads only supported engine parameters through a registered J2534 driver.
- The explicit OBD-II Health Check is read-only and bounded to responder 0x7E8: Mode 01 PID 01 readiness/MIL, advertised Mode 02 freeze-frame PIDs from a small standard set, Modes 03/07/0A DTC reads, and raw Mode 06 results. It does not clear codes, sweep other response IDs, or claim Toyota all-ECU coverage. A timeout/negative response is recorded as such, not interpreted as a fault or proof of absence.
- Opt-in Mode 09 candidate identification is a separate explicit action. It checks the support bitmap before requesting VIN/CALID/CVN, stores full VIN only in the private local identity file, masks VIN in UI/API/events, and never changes the active profile. Do not share `data/identification/obd-identity.json` without reviewing it.
- Historical user reports describe eight Mode 01 engine parameters read on the target car through Autel. This predates or lacks an exact app-build identifier and does not certify the current Portable executable; see `VEHICLE_VALIDATION.md`.
- Prior GTS+ Health Check reports showed Engine `Com`, `DTC 0`; a later separate Engine request timed out. Archived GTSE Battery/Motor Generator data are historical records, not proof of current live ECU access.
- A successful J2534 Probe confirms that the registered driver can be opened and queried for its version. It does not confirm vehicle communication or compatibility with every scanner.
- Live requests must not be retried through a second adapter after an ambiguous timeout or disconnect.
- ECU writing, Security Access, DTC clearing, Active Tests, programming, coding, and calibration changes are not available.
- Toyota-specific engine and ECU route reads require the selected local profile to match FAW China Corolla Cross Hybrid 2026 / MXGH10L-BHXJBC / M20G-FXS. Another profile may browse the cards but cannot start these requests.
- Toyota Live catalog scan holds one J2534 channel open and sends a read-only UDS F181 request sequentially to each of 23 curated routes, with up to one same-channel retry after timeout and a 100 ms inter-route pause. It does not sweep arbitrary CAN IDs. A timeout is inconclusive, not proof of absence. Route-local errors are recorded and skipped; a real VCI disconnect or filter-cleanup failure stops the scan. HV Battery/Motor Generator measurement DID polling remains disabled pending exact-vehicle definitions.
- USB/Bluetooth connection type is an optional manual annotation in Settings; it does not control the VCI's physical path. The J2534 API does not report that path.
- Engine DID `0x1BDD` remains excluded from automatic polling.
- ISO-TP analysis, catalogs, imports, replay, and synthetic scenarios operate on saved or synthetic data only. They do not send Flow Control or diagnostic requests.
- Keep VINs, recordings, factory archives, and vendor DLLs out of public commits. The repository `.gitignore` excludes these by default.
