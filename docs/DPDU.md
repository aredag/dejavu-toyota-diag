# D-PDU status

The public source application does not include a D-PDU provider backend. It uses isolated x86/x64 J2534 workers for registered drivers. D-PDU provider APIs and vendor XML files found in local installations are machine-specific and are not included in public Git or Portable.

Earlier local static inspection of an Autel D-PDU DLL/XML does not prove that the provider works with this app, that it supports MaxiVCI Mini on the target vehicle, or that redistribution is permitted. A future backend needs vendor-supported provider lifecycle, architecture checks, resource cleanup, deterministic offline fixtures, and separate physical-adapter validation. Do not add a shim into GTS+.
