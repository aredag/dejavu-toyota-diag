# Changelog

## 0.21.0-dev4

- Show current OBD-II readings and timestamps directly in Connection Manager, including stale-data and disconnected states.

## 0.21.0-dev3

- Correct Mode 01 Health Check PID echo handling and validate CAN DTC count-prefixed responses with test vectors.
- Follow advertised Mode 01 support pages and capture otherwise unhandled advertised PIDs once as raw bytes.
- Add a local GTSE signal inventory exporter with archive hashes and archive-only evidence labels.

## 0.21.0-dev2

- Added a one-shot read-only standard OBD-II Health Check for readiness, bounded freeze-frame PIDs, stored/pending/permanent DTCs, and raw Mode 06 results.
- Toyota Live scan results now show extended addressing bytes where present.
- Added DTC and bitmap test vectors.
- Documented local factory-reference provenance and copying restrictions. Factory pages and raw archives remain local.

## 0.21.0-dev1

- Add a one-shot read-only standard OBD-II Health Check in Connection Manager: Mode 01 MIL/readiness, an advertised bounded Mode 02 freeze-frame subset, Modes 03/07/0A DTCs, and raw Mode 06 results from responder 0x7E8.
- Decode SAE-format DTC byte pairs and retain raw response bytes, status, NRC, and request timing in the local session report. No DTC clearing or Toyota all-ECU claim is added.
- Label coverage and limitations in English and Russian so standard emissions OBD is clearly distinguished from Toyota GTS Health Check.
- Show Toyota Live request/response extended-address bytes when a catalog route uses them, preserving the distinction between shared CAN ID pairs.

## 0.20.0-dev1

- Keep Toyota Live's J2534 channel open across the full catalog scan; install and remove one route filter at a time instead of reconnecting the channel per ECU.
- Retry an F181 timeout once on the same channel after a short pause; record attempt count and per-attempt timing. Continue after route-specific negative replies, filter errors, and other recoverable request errors; stop only when the VCI disconnects or filter cleanup fails.
- Add a saved USB/Bluetooth/unspecified connection-type label. Mark it as manually selected metadata because J2534 does not report the PC-to-VCI transport; include it in live status and recording context.

## 0.19.0-dev1

- Add Toyota Live inventory scan for all 23 locally catalogued CAN routes, issuing one read-only UDS F181 identification request per route, sequentially with a 1.5-second response window and 100 ms pause.
- Record responding, unidentified, negative-response, and timeout outcomes with ECU name, CAN route, latency, and calibration match in a local session file; allow Stop to cancel the pass and export its report.
- Include HV Battery and Motor Generator as catalog candidates in the scan. Their archive-observed routes do not prove fitment or live response, and measurement DIDs remain unpolled pending exact-vehicle evidence.
- Keep the scan behind the exact manually selected FAW China Corolla Cross Hybrid 2026 / MXGH10L-BHXJBC / M20G-FXS profile gate; no arbitrary CAN-address discovery is performed.

## 0.18.0-dev1

- Expand live standard OBD-II Mode 01 polling to the advertised, explicitly decoded PID set 01–11, 0C–11, and 1F, including fuel status, trims, pressure, timing, and monitor/freeze-frame metadata.
- Keep source and timestamp with live values; display ECU 0x7E8 origin and report advertised, received, unsupported, and not-polled states distinctly.
- Avoid representing raw status-only responses as numeric zero; count valid raw responses in PID coverage.
- Clarify that experimental Toyota Engine reads show raw responses to five archive-observed requests and do not provide all-ECU live diagnostics.
- Keep manufacturer-specific hybrid DIDs outside automatic polling pending exact-vehicle response evidence.

## 0.17.9-dev1

- Replace generic English tooltips with specific translations for stable-ID controls across ECU discovery, connection, recording, trace analysis, catalog import, and exports; the full visible-control audit now finds no generic hover fallback.
- Keep stable help keys in the locale packs and extend audits to require every observed ID and reject generic hints where a control-specific translation exists.

## 0.17.8-dev1

- Audit delayed hover help across visible controls on every screen in both languages; prevent untranslated Russian tooltip text from appearing in English and provide contextual English fallback guidance.
- Add stable namespaced locale keys for browser dialogs and fallback help, while retaining legacy source-string compatibility.
- Load available language options from the locale index and validate explicit keys across every registered language pack.
- Document how to add language packs and expand the UI copy collector to inspect all hoverable controls.

## 0.17.7-dev1

- Fix the English Engine ECU card hover tooltip and refresh the visible tooltip when the interface language changes.
- Add Edge regression coverage that checks the Engine tooltip in English and Russian; collect delayed hover help during the localization audit.

## 0.17.6-dev1

- Route browser confirmation dialogs through the active locale dictionary so Mode 09 consent and app exit confirmations follow English/Russian Settings.
- Expand Edge smoke coverage for localized native dialogs and Mode 09 tooltips; audit all rendered screens in both languages and fail when Russian remains in English UI.
- Document `appLocale.t()` as the required path for browser-native prompt strings.

## 0.17.5-dev1

- Add a separate opt-in OBD-II Mode 09 candidate identification action for supported VIN, CALID, and CVN PIDs.
- Keep full VIN only in a private local identity file; expose a mask through UI/API/events and do not record or automatically change the vehicle profile.
- Add synthetic Mode 09 parser vectors, consent-gate coverage, and Connection Manager privacy status.

## 0.17.4-dev1

- Show an unidentified vehicle label for non-target profiles; label the exact FAW profile as manually selected and unverified.
- Document standards-based vehicle identity and staged ECU/parameter discovery limits and options.
- Display the author's full name in Settings and the MIT copyright notice.

## 0.17.3-dev1

- Add a Settings editor for the active vehicle's make, model, year, family, engine, and market; preserve local VIN and adapter configuration and keep the Toyota route gate exact-profile-only.
- Add API validation and offline Edge coverage for switching between the FAW target and another vehicle profile.
- Add sanitized screenshots of the Overview and offline ECU catalog to the README.
- Refresh the Portable executable, version notes, and checksum manifest together.

## Documentation update — 2026-12-08

- Record historical Autel Mode 01 and GTS+ / GTSE evidence separately from validation of the current executable.
- Publish the current state, OBD-II coverage, Toyota catalog applicability, D-PDU status, and phased roadmap; source-control project documentation while keeping private logs and vehicle files excluded.
- Add J2534/GTS+ boundaries, a read-only session checklist, and separate offline versus physical verification plans.

## 0.17.2-dev1

- Scope Toyota-specific ECU route and engine reads to the exact manually selected FAW China Corolla Cross Hybrid 2026 / MXGH10L-BHXJBC / M20G-FXS profile.
- Keep route cards visible for other profiles as references while suppressing live request controls and rejecting direct API attempts.
- Add automated mismatch tests and test profile switching in the Edge smoke workflow.

## 0.17.1-dev1

- Show the offline Toyota ECU route catalog as cards on clean Portable installs, with unknown connection status clearly separated from saved Health Check responses.
- Display the selected vehicle profile above the ECU board and state that it was selected manually, not decoded from VIN.
- Add a user-facing integration registry with origin, revision, license, mode, diagnostic value, and limits; record Toyota CLI as research-only pending redistribution licensing and toolchain compatibility.
- Extend offline API and Edge smoke coverage for the ECU board, profile, integration registry, and language switching.

## 0.17.0-dev1

- Added an English-first interface with a persistent English/Russian language selector in Settings.
- Separated translations into locale JSON files and added a rendered-screen localization audit workflow.
- Added a downloadable Windows Portable folder with a clean first-run profile; private vehicle data and vendor DLLs are excluded.
- Documented standard OBD-II Mode 01 through registered J2534 drivers and stated the setup requirements and limits for other adapter types.
- Kept saved-trace analysis, candidate-only catalog import, x86/x64 app-owned J2534 workers, and existing safety boundaries.

## 0.16.0-dev1

- Added bounded offline ISO-TP multi-frame reassembly for explicitly labelled saved CAN frames.

## 0.15.0-dev1

- Added the offline Toyota catalog UI and API in the local build. The upstream revision reviewed for that build did not include a license file, so the helper and database are not included in the public Portable package.
\n
