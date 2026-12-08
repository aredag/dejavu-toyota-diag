# Changelog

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
