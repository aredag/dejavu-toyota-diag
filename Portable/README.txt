# MyToyotaDiagnostics Portable

Windows x64 Portable package, version 0.17.0-dev1. Run `MyToyotaDiagnostics.exe`.

The first-run profile is empty. The app keeps settings and any recordings in this folder. Do not share logs or recordings without checking them for VIN and other personal vehicle data.

For live standard OBD-II Mode 01, install a supported J2534 driver's official vendor package and make sure it registers with Windows. The app includes x86/x64 worker processes, not vendor DLLs. A successful Probe checks only the driver's availability, not vehicle compatibility.

See the repository README for adapter requirements, safety limits, and catalog licensing details.
