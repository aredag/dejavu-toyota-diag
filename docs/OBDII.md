# OBD-II coverage and status

Version 0.21.0-dev3 follows advertised Mode 01 support pages through `E0`. Advertised PIDs outside the decoded streaming set are read once and retained as raw bytes. A failed support page leaves later coverage unknown. Health Check validates the Mode 01 PID echo and handles the CAN DTC count byte separately.

## Current supported path

The application can request standard OBD-II Mode 01 engine parameters through a registered J2534 driver. It checks advertised PID support before reading. Availability depends on the vehicle, ECU state, selected protocol, driver, adapter, and PID bitmap. A successful driver Probe only verifies that the registered DLL opens and returns version information; it does not prove vehicle communication.

The current read-only live subset is PIDs `01`–`11`, `0C`–`11`, and `1F`, but only when ECU `0x7E8` advertises them in its bitmap. It decodes monitor status, freeze-frame trigger DTC bytes, fuel-system state, calculated load, coolant temperature, fuel trims, pressure, intake pressure, RPM, speed, timing, intake temperature, MAF, throttle, and run time. PID `02` remains raw DTC bytes; it is not presented as a fault description. The worker polls sequentially with a 250 ms inter-PID delay and 750 ms cycle delay; actual refresh period is longer and depends on adapter/ECU response timeouts. Advertised support pages are followed, and other advertised PIDs are captured once as raw bytes. This does not provide complete OBD service coverage or multi-ECU polling.

## One-shot OBD-II Health Check

Connection Manager offers a separate **Read-only OBD-II Health Check** action. It opens one J2534 channel and reads standard Mode 01 PID 01 (MIL, reported DTC count, readiness bytes), Mode 02 PID 00 frame 00 and a bounded set of advertised freeze-frame PIDs (DTC trigger, load, coolant, RPM, speed, intake temperature, throttle), Modes 03/07/0A (stored, pending, permanent DTCs), and Mode 06 raw monitor-test data. DTC bytes use the standard SAE J2012 encoding; freeze-frame samples and Mode 06 remain raw where a reliable decoder is not included. Each request has a 1.5-second response window, runs once, and is recorded locally with response state, raw bytes, and timing. It is scoped to standard response ECU `0x7E8`; other responding ECUs and Toyota-specific DTC/Data Lists are not included. It never clears DTCs. A timeout or unsupported service is inconclusive and is not converted into an ECU fault.

Historical user reports record eight engine parameters read on the target car through Autel using Mode 01. The precise application build and raw capture were not identified in the chat record; see [vehicle validation](VEHICLE_VALIDATION.md). Do not describe this as a current-build hardware test.

## Coverage boundary

Generic OBD-II is generally powertrain/emissions focused. Values shown on the J2534 / Live screen are real-time responses when connected; reports and traces can also be reviewed offline. Support for a service, PID, freeze-frame item, VIN/calibration identifier, or enhanced manufacturer data must be established from a real response. ECU cards and third-party catalogs do not establish support by themselves. The current app does not claim every OBD-II service or every scanner is supported.

Mode 04 clears emissions diagnostic information and is outside the normal read-only workflow. Do not add it as an ordinary dashboard action. Do not present unsupported services as implemented. Record each live value with source ECU/service/PID, units, timestamp, and status when the corresponding feature exists.

## Adapter scope

Current live transport is via registered J2534 drivers and isolated x86/x64 workers. Other ELM327 serial, Bluetooth, Wi-Fi, native CAN, and D-PDU transports require separate implementations and physical-device validation. Compatibility must be stated per adapter, driver version, architecture, protocol, and vehicle test.

## Opt-in Mode 09 candidate identification

The Connection Manager offers a separate, explicit Mode 09 action. After confirmation, the worker requests PID 00 and only then requests PID 02 (VIN), 04 (CALID), and 06 (CVN) when the ECU advertises them. This is a generic candidate identity result from response address 0x7E8; it does not identify the vehicle model or promote the active profile. Other responding ECU addresses and multi-ECU arbitration are not implemented.

The full VIN is stored only in `data/identification/obd-identity.json` with private file permissions where supported. The UI/API expose only a masked VIN; Mode 09 does not create a session recording, and raw VIN is removed before events reach normal session logs. Treat CALID/CVN and the local identity file as sensitive. No live vehicle verification was done for this implementation.
