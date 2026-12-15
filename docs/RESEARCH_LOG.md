# Research log

## 2026-12-15 — local Health Check and OBD review

The local GTS PDF lists 30 systems. The OBD record advertised PIDs 13, 1C and 20 beyond the streaming set. Health Check interpreted the PID echo as the status byte; the parser now validates and removes it. Count-prefixed CAN DTC responses are validated separately. Historical raw reports remain private. Archived GTSE signals are inventory evidence only and do not authorize live DID polling.
