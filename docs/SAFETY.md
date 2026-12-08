# Safety boundary

- Standard OBD-II Mode 01 is the supported live diagnostic path. It checks the reported PID bitmap and reads only supported engine parameters through a registered J2534 driver.
- A successful J2534 Probe confirms that the registered driver can be opened and queried for its version. It does not confirm vehicle communication or compatibility with every scanner.
- Live requests must not be retried through a second adapter after an ambiguous timeout or disconnect.
- ECU writing, Security Access, DTC clearing, Active Tests, programming, coding, and calibration changes are not available.
- Toyota-specific engine and ECU route reads require the selected local profile to match FAW China Corolla Cross Hybrid 2026 / MXGH10L-BHXJBC / M20G-FXS. Another profile may browse the cards but cannot start these requests.
- Engine DID `0x1BDD` remains excluded from automatic polling.
- ISO-TP analysis, catalogs, imports, replay, and synthetic scenarios operate on saved or synthetic data only. They do not send Flow Control or diagnostic requests.
- Keep VINs, recordings, factory archives, and vendor DLLs out of public commits. The repository `.gitignore` excludes these by default.
