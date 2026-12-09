# Vehicle validation record

**Updated:** 2026-12-08. This record distinguishes historical user-reported checks from validation of the current Portable executable. No live vehicle was connected during development or release validation of the current 0.21.0-dev1 build.

## Historical checks reported in prior chats

The user previously reported that eight engine parameters were read from the vehicle with Autel through standard OBD-II Mode 01. The exact application executable/version, adapter model/firmware, parameter names, and original raw capture are not identified in the chat record reviewed on 2026-12-08. Treat this as a real historical vehicle check, but do not attribute it to the current 0.17.2-dev1 EXE without matching logs or a repeatable report.

Prior GTS+ chat records describe attached Health Check reports where Engine was `Com` with `DTC 0`. A subsequent separate Engine menu attempt reported a communication timeout/status equivalent to “communication OK in past times but not responding now.” This indicates a successful Engine response during Health Check and a later failed attempt; it does not establish a persistent ECU fault or current live connectivity.

The same prior chats describe saved GTSE captures containing HV Battery measurements (cell voltages, temperatures, and SOC) and a short Motor Generator recording. Those are historical measurements from saved files, not proof that the current public Portable build can connect to or live-poll those ECUs. A short stationary capture is not a battery health/capacity test.

No VIN is recorded here. Private Health Check PDFs, GTSE/GTSR files, VINs, and local paths must remain outside public Git.

## Evidence labels

| Capability / observation | Evidence class | Scope and limit |
|---|---|---|
| Eight engine parameters via Autel, standard OBD-II Mode 01 | User-reported, confirmed on vehicle historically | Exact app build, scanner details, and raw capture not identified in reviewed chat record. |
| Engine `Com`, `DTC 0` in GTS+ Health Check | User-provided report, confirmed on vehicle historically | Successful at Health Check time; a later separate Engine attempt timed out. Not a current connectivity guarantee. |
| HV Battery and Motor Generator data in GTSE | User-provided saved-archive evidence | Historical recorded data. Does not prove direct live support in the current app. |
| 23 ECU route cards in app | Offline catalog / reference | A card is not proof that an ECU replied. |
| Target-profile route gate in 0.17.2-dev1 | Synthetic API/UI/worker fixtures | Enforces profile scope; does not validate the target car or adapter. |
| Engine DID `0x1BDD` | Excluded from auto-poll | Remains excluded regardless of unrelated historical Engine connectivity. |

## Next repeatable validation

When the user explicitly authorizes an on-car session, capture the adapter make/model/firmware, app version and executable hash, selected vehicle profile, connection state, and the exact read-only request list. First repeat supported OBD-II Mode 01 reads and save a local redacted report. Separately run Health Check in GTS+ and compare Engine communication status. Do not automatically retry an ambiguous request through another adapter, scan unknown DIDs, clear codes, or invoke service functions. For Toyota modules, test one documented/allowlisted read at a time and preserve the raw response locally.
