# OBD-II coverage and status

## Current supported path

The application can request standard OBD-II Mode 01 engine parameters through a registered J2534 driver. It checks advertised PID support before reading. Availability depends on the vehicle, ECU state, selected protocol, driver, adapter, and PID bitmap. A successful driver Probe only verifies that the registered DLL opens and returns version information; it does not prove vehicle communication.

Historical user reports record eight engine parameters read on the target car through Autel using Mode 01. The precise application build and raw capture were not identified in the chat record; see [vehicle validation](VEHICLE_VALIDATION.md). Do not describe this as a current-build hardware test.

## Coverage boundary

Generic OBD-II is generally powertrain/emissions focused. Support for a service, PID, freeze-frame item, VIN/calibration identifier, or enhanced manufacturer data must be established from a real response. ECU cards and third-party catalogs do not establish support by themselves. The current app does not claim every OBD-II service or every scanner is supported.

Mode 04 clears emissions diagnostic information and is outside the normal read-only workflow. Do not add it as an ordinary dashboard action. Do not present unsupported services as implemented. Record each live value with source ECU/service/PID, units, timestamp, and status when the corresponding feature exists.

## Adapter scope

Current live transport is via registered J2534 drivers and isolated x86/x64 workers. Other ELM327 serial, Bluetooth, Wi-Fi, native CAN, and D-PDU transports require separate implementations and physical-device validation. Compatibility must be stated per adapter, driver version, architecture, protocol, and vehicle test.
