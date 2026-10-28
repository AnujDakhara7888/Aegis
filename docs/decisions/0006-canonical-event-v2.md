# ADR 0006: Canonical event version two

Status: proposed, 2026-10-28.

## Context

Event v1 is frozen and has permanent vectors. The expanded cross-layer contract
requires explicit encoding version, source sequence, process/agent identity,
request correlation, and the predecessor hash inside canonical bytes. Rewriting v1
would invalidate existing evidence.

## Decision

Retain v1 read and verification support. Introduce a separate event schema v2 with
fixed-order big-endian fields, bounded length-prefixed bytes, explicit optional
markers, no floats, and domain `AEGIS-EVENT-V2`. Canonical v2 bytes include the
previous event hash and exclude only the resulting event hash.

Compute `SHA-256("AEGIS-EVENT-HASH-V2" || canonical_event_v2_without_event_hash)`.
Record checksums, signatures, and presentation JSON remain outside canonical event
bytes. Exact field layout and permanent Go/C/Python fixtures must be frozen before
the writer is used by the kernel bridge.

## Consequences

V1 runs remain valid but cannot be silently mixed with v2 records. Conversion, if
ever added, creates a new run with explicit provenance rather than rewriting history.
