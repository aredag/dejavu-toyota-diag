# Vehicle and ECU discovery

## What the app can establish today

| Source | What it can show | What it cannot establish |
|---|---|---|
| J2534 driver registry and Probe | Installed registered driver, PE architecture, and whether its DLL opens and reports a version | That the VCI communicates with a vehicle, which vehicle is attached, or which ECUs are fitted |
| OBD-II Mode 01 supported-PID bitmap | The Engine response at the standard OBD address and the selected supported emissions-related engine parameters | A full vehicle identity or a map of every body, hybrid, safety, and chassis ECU |
| Imported Health Check | ECUs that the source report marked as responding, with the report's own timestamp and VIN scope | Current live presence; it remains an imported historical record |
| Included Toyota route catalog and GTSR observations | Candidate/reference CAN routes and saved responses with provenance | Proof that a card is fitted or responds on a different model, market, or model year |
| Per-ECU candidate check | A small, explicitly catalogued route check where the app already has a candidate definition | General-purpose scanning of every possible CAN address, service, or DID |
| Toyota Live catalog scan (0.20.0-dev1) | Sequential read-only F181 identification attempt on each of 23 curated target-profile routes, including HV Battery and Motor Generator; one same-channel retry after timeout | Proving all fitted modules or reading their measurement Data Lists; no arbitrary CAN address sweep |

The sidebar now says **Vehicle not identified** for a non-target profile. When the exact FAW profile is selected, it says that this is a manual, unverified profile. Neither label claims that a connected vehicle was recognized. The selected profile and its evidence remain visible in vehicle screens.

## Useful automation to add in stages

1. **Standard OBD identity, opt-in:** add SAE J1979 Mode 09 PID 02 VIN and, if advertised, calibration ID/CVN as a separate local read-only workflow. Keep VIN local, masked in the UI and redacted from exports by default. Treat the result as an identity candidate; VIN decoding can narrow manufacturer/model year, but does not by itself prove exact trim, market, engine, or equipment.
2. **Standard powertrain coverage:** expand only from each ECU's advertised supported-PID bitmap. Show requested, supported, responded, unsupported, and timed-out states. Add standard read-only OBD services as distinct, user-visible checks with pacing and synthetic vectors; never turn an unsupported PID into an inferred signal.
3. **Evidence-driven ECU inventory:** Toyota Live checks the 23 locally catalogued routes using F181 reads on one persistent J2534 channel. Merge these session replies with imported Health Check and saved GTSR evidence using separate `live this session`, `local archive`, `catalog candidate`, `simulation`, and `unknown` statuses. Never count static catalog cards as detected blocks.
4. **Vehicle-specific identity:** use only documented, allowlisted identification reads for the selected profile, record the exact ECU and raw response locally, and require agreement between independent identifiers before promoting a model candidate. Keep other Toyota markets and other makes in separate profiles.
5. **Parameter catalog:** import source-attributed PID/DID definitions and declarative bounded formulas. Require units, byte layout, scaling, signedness, source/version/license, applicability, and verification status. A formula from another market/model stays a candidate until validated.

Toyota Live checks all 23 curated route candidates on one persistent J2534 channel using one F181 identification read per route. It waits up to 1.5 seconds and retries a timeout once on the same channel after a 500 ms pause, then waits 100 ms before the next route. It records route replies, NRCs, filter errors, and timeouts but does not infer module absence from silence. Route-local errors do not block later candidates; a reported VCI disconnect or receive-filter cleanup failure stops the scan. It is not a complete enumeration of every possible ECU. Measurement DIDs for HV Battery and Motor Generator remain disabled until exact-profile support evidence is available.

There is no universal standards-based command that safely enumerates every ECU on every passenger vehicle. A J2534 interface is a pass-through communication API; the vehicle's addressing, gateway rules, supported services, and fitted modules still determine what can be discovered. Unbounded CAN-address or UDS-DID sweeps can create traffic, timeouts, and misleading matches, so they are not the discovery strategy for this app.

## Recommended first live discovery workflow

1. Start with driver Probe; it does not identify the car.
2. Run the existing bounded Mode 01 check and save the supported-PID bitmap and responses.
3. Use the separate, explicit Mode 09 identity action when needed; keep the VIN private and treat other identity fields as candidates.
4. Import a saved GTS+ Health Check or GTSR trace for historical ECU inventory. The app can compare those observations offline without intercepting a GTS+ session.
5. For the exact selected FAW profile, run Toyota Live's bounded F181 route scan. A timeout is inconclusive; use matching calibrations and source records to assess replies. Measurement DIDs remain individually gated by exact evidence.

No vehicle was connected during implementation of the Toyota Live route scan. The only requests added are read-only F181 identification per curated route, with at most one same-channel retry after a timeout; each attempt has a 1.5-second response window, the retry waits 500 ms, and routes are separated by 100 ms.

## References

- [California Air Resources Board: vehicle OBD requirements cite SAE J1979 Mode 09 VIN, CAL ID, and CVN fields](https://ww2.arb.ca.gov/sites/default/files/barcu/regact/2021/obd2021/fro-obdiienforcement.pdf#page=5)
- [SAE International: J2534 pass-through interface overview](https://saemobilus.sae.org/standards/j25341_200412-recommended-practice-pass-thru-vehicle-programming)
- [AUTOSAR Diagnostics: UDS DID F190 references the VIN](https://www.autosar.org/fileadmin/standards/R26-11/AP/AUTOSAR_AP_SWS_Diagnostics.pdf#page=22)
\n
