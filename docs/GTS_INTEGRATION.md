# GTS+ integration boundary

The application handles selected saved GTS/GTSE/GTSR/Health Check material as local input for inspection and replay. It does not inject a proxy or shim into GTS+, and it does not claim to be the GTS+ application or to share its live transport.

Do not run a direct J2534 session and GTS+ against the same VCI at the same time. For later vehicle validation, close the current diagnostic session cleanly before starting GTS+ Health Check, and preserve the original exports locally. Avoid automatic collection from private directories.

Prior user-provided Health Check reports were summarized as Engine `Com`, `DTC 0`; a later separate Engine menu request timed out. Saved GTSE records were described as containing HV Battery data and a short Motor Generator recording. These are historical observations, not current-build live connectivity evidence. See [vehicle validation](VEHICLE_VALIDATION.md).

Imported archives must preserve source identity and archive membership. A saved record can appear in multiple cumulative exports; duplicate content must not be mistaken for a new measurement. VIN and local paths are private and must be redacted from public reports.
