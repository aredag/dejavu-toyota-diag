# Integration architecture

The **Integrations** screen and `src/cmd/app/integrations.json` are the inventory of diagnostic capabilities and external tools. Every entry records its stable ID, category, state, source/revision, license, operating mode, diagnostic value, and limits. This lets the app distinguish code that is active from candidate data and research that is not shipped.

## Admission stages

1. **Discovered** — source URL and exact revision are recorded; no data is trusted.
2. **Reviewed** — license, dependencies, platform, formats, safety behavior, and privacy are checked.
3. **Catalog only** — imported definitions are inert metadata with provenance; confidence is candidate until vehicle applicability is independently established.
4. **Offline feature** — parsers and analysis run on user-selected saved files or synthetic fixtures. They do not access a vehicle transport.
5. **Read-only live capability** — separate adapter/service with an explicit allowlist, visible user action, bounded timeout, cancellation, and provenance in the resulting record. Never enable automatically from catalog rows.

Each future adapter should expose a capability descriptor and a narrow interface. Transport providers (J2534, ELM serial/TCP, D-PDU) should be isolated from protocol services (OBD-II, UDS, ISO-TP) and from analyzers/importers (GTSE/GTSR/DDB/OBDb). A simulator implements the same protocol-facing interface but carries an immutable `SIMULATION` origin in every output. UI workflows consume capability metadata and result objects; they should not call vendor libraries or parse arbitrary imported formulas.

## Data and safety contract

- Preserve source URL, exact revision, license, original identifiers, import time, and verification state for catalog records.
- Model/market/year/engine applicability is separate from protocol validity. FAW China MXGH10L-BHXJBC / M20G-FXS evidence must not be inferred from another Toyota platform.
- A missing ECU response remains unknown or not observed; it is not a fault or proof that the ECU is absent.
- The saved Toyota route evidence is scoped to FAW China Corolla Cross Hybrid 2026 / MXGH10L-BHXJBC / M20G-FXS. Live route checks are blocked unless the selected local profile matches all these fields.
- Exports must state source type, vehicle profile, timestamps where available, and whether data is live, imported, replayed, or simulated. Strip VIN by default and ask before including it.
- Never allow a repository integration to expand the live-read allowlist. Engine DID `0x1BDD` remains excluded from automatic polling.
- License and dependency gates apply to executable code, databases, sample data, and generated binaries independently.

## Toyota CLI review

The reviewed checkout is `kaikozlov/toyota-diagnostics` at `6df0e24d5e696a33d5dd3acd27234ec26e12cb56`. Its README describes an offline Toyota catalog CLI plus live commands, and its Go module requires Go 1.27.3 with a Git LFS catalog. No LICENSE, COPYING, or NOTICE file was present in that commit's recursively listed tree. The local checkout also contains unrelated uncommitted changes and is left untouched. It is listed as research only; code, database, and executable are not copied or launched from this app. Re-review when upstream publishes a redistribution license and the toolchain/catalog format can be validated.

## Audit priorities

- Add normalized vehicle-profile detection from explicit user selection or imported report metadata; retain provenance and confidence. VIN-only guesses must stay hypotheses.
- Add more offline format adapters and differential trace comparison before broadening live transports.
- Provide portable JSON/CSV exports with redaction controls and a visible evidence summary.
- Keep each transport optional and independently testable; do not bundle vendor DLLs without redistribution rights.
- Require synthetic tests, parser fixtures, locale coverage, and a user-facing registry entry for each admitted integration.
