# MyToyotaDiagnostics Portable

Windows x64 Portable package, version 0.21.0-dev2. Run `MyToyotaDiagnostics.exe`.

The clean profile is set to FAW Toyota Corolla Cross Hybrid, China, 2026, MXGH10L-BHXJBC / M20G-FXS. This is a manually selected reference profile; the VIN is blank and no personal Health Check or recordings are included. The ECU board shows 23 offline route-reference cards. These cards do not mean the vehicle responded; import a saved Health Check to see observed results.


Toyota Live provides a sequential, read-only F181 inventory pass over 23 curated CAN route candidates, including HV Battery and Motor Generator. It keeps one J2534 channel open, waits up to 1.5 seconds per request, retries timeouts once on that channel after 500 ms, and pauses 100 ms between routes. It records responses, NRCs, filter errors, timeouts, and calibration matches. A timeout does not prove a module is absent; this is not a sweep of every possible ECU address. Measurement DIDs for HV Battery and Motor Generator are not polled yet.

In **Settings → J2534 adapter**, USB/Bluetooth can be labelled for session records. This is a manual note; J2534 does not report the PC-to-adapter transport, and the selection does not control the physical connection.

The app keeps settings, any recordings, and optional OBD Mode 09 identity data in this folder. The separate Mode 09 action requires confirmation; it can save full VIN in `data/identification/obd-identity.json`, while the interface shows only a mask. Do not share that file, logs, or recordings without checking them for vehicle data.

For real-time standard OBD-II Mode 01, install a J2534 driver's official vendor package and make sure it registers with Windows. The app polls its explicitly decoded PID subset only when ECU 0x7E8 advertises those PIDs. The Live screen shows source, value, and update time; actual refresh speed varies with adapter and ECU response time. This is powertrain/emissions data, not all-ECU hybrid coverage. The app includes x86/x64 worker processes, not vendor DLLs. A successful Probe checks only the driver's availability, not vehicle compatibility. Connection Manager also has a one-shot read-only standard OBD-II Health Check for readiness, supported freeze-frame samples, stored/pending/permanent DTCs, and raw Mode 06 data from 0x7E8. It does not clear codes or scan Toyota ECUs beyond that standard responder.

Historical checks reported for the target vehicle include eight engine parameters read through Autel using standard OBD-II Mode 01, plus GTS+ Health Check showing Engine `Com`, `DTC 0`. A later separate Engine menu request timed out. These reports do not certify the current 0.21.0-dev2 executable or every ECU; see `docs/VEHICLE_VALIDATION.md` in the source repository.

English is the default. Open **Settings → Interface language** to switch to Russian. The **Integrations** screen lists bundled features and research candidates with their sources and limits. Use **Settings → Vehicle profile** to edit the active vehicle identity manually; it does not decode VIN or change adapter settings. Toyota-specific routes remain restricted to the exact FAW profile.

See the repository README and `docs/INTEGRATIONS.md` for adapter requirements, safety limits, and catalog licensing details.

Author: Andrei Cravtov.
\n
