# Permanent event v2 vectors

These fixtures freeze logical event v2 values, exact canonical bytes, and event
hashes. Go and an independent Python standard-library implementation must reproduce
them. A future SBUnix C encoder must consume the same files before ADR 0006 can be
accepted for the kernel bridge.

Do not regenerate expected values during tests. Any incompatible byte-layout change
requires a new encoding/schema version and ADR.
