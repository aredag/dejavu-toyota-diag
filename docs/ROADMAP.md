# Roadmap

Roadmap for broad, evidence-based OBD-II and Toyota diagnostics. The target priority is FAW Toyota Corolla Cross Hybrid 2026, China, MXGH10L-BHXJBC, M20G-FXS; support for other vehicles should grow through clearly separated generic OBD-II and vehicle-specific profiles.

## P0 — preserve evidence and safe behavior

- Keep catalog cards distinct from ECU responses and preserve evidence labels across screens and exports.
- Keep Toyota routes scoped to exact manually selected profile; never expand the direct-read allowlist from a third-party database.
- Maintain the `0x1BDD` Engine auto-poll exclusion.
- Keep old GTSE/GTSR, partial logs, duplicate archive membership, and replay behavior working.
- Keep the manually editable active profile distinct from a future multi-profile/evidence manager; only the exact FAW profile can satisfy the existing Toyota route gate.

## P1 — make live OBD-II usable and transparent

- Provide clear connection state, adapter/driver identity, supported PID list, request pacing, timeout/cancel handling, and local session recording.
- Extend the opt-in Mode 09 candidate flow with multiple responder addresses and explicit user-controlled profile matching; current implementation reads only 0x7E8 and never auto-promotes.
- Merge live-session ECU responses and imported Health Check/GTSR evidence without treating static route cards as detected ECUs.
- Keep the one-shot OBD-II Health Check bounded and response-driven; extend standard service coverage only with fixtures and correct multi-frame handling, and keep this separate from Toyota all-ECU coverage.
- Add unit-aware graphs, pause/resume, CSV/JSON export, and a privacy-safe report with VIN redacted by default.
- Exercise state transitions with synthetic adapters and x86/x64 workers before any vehicle test.

## P1 — Toyota ECU coverage

- Build an explicit profile/evidence manager for local archive, confirmed-on-vehicle, simulated, hypothesis, candidate, and unverified evidence.
- Import exact FAW local documentation/catalog data with source and applicability metadata, without exposing private factory data externally.
- Make a safe allowlisted ECU read workflow visible and cancellable; add only a small, justified request set with exact profile scope and rate limits.
- Add raw-response retention and source-linked decoding for DTC, DID, SID, NRC, and Data List values.
- Expand only after each route is justified by exact-vehicle documentation or repeatable on-car response evidence.

## P2 — broader tools and exports

- Create evidence-preserving trip/report bundles with source hashes, timestamps, parser version, profile scope, privacy state, and archive membership.
- Add import-only DTC and DBC/ARXML catalog support with per-record license/provenance and candidate status.
- Add an app-owned isolated ELM327 simulator; implement a separate ELM transport only after deterministic fixtures and device-specific validation.
- Evaluate D-PDU, DoIP, CAN FD, and native CAN independently; no compatibility claim before real-device checks.

## P3 — maintainability

- Migrate localization to stable message IDs and test every rendered screen in English/Russian.
- Split large UI/API modules incrementally behind current contracts.
- Keep integration admission decisions in the visible registry and source ledger.

## Historical on-car evidence

Eight standard OBD-II Mode 01 engine parameters, GTS+ Engine Health Check communication, and archived HV Battery/Motor Generator measurements were reported in earlier sessions. Their exact app build/device details vary or are unknown. See [VEHICLE_VALIDATION.md](VEHICLE_VALIDATION.md); this is not validation of the current executable.
