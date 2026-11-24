# Canonical event encoding v1 (frozen)

This document precedes the encoder implementation. Any change to the byte layout,
meaning of existing enum values, or permanent golden vectors requires a new event
schema version and an ADR. Domain strings are ASCII with no NUL or newline.

## Primitives

`u16`, `u32`, `u64`: unsigned integers of exactly 2, 4, 8 bytes, big endian.
`i64`: exactly 8 bytes, big-endian two’s-complement; conversion modulo 2^64.
`string`: u32 UTF-8 byte length then exactly those bytes. Valid Unicode scalar
values only. No normalization, case folding, terminator, or locale transformation.
`bytes`: u32 length then bytes, where a variable byte array is needed. Payload
bytes are not embedded in event encoding v1; only their digest and size are.
`digest`: fixed 32 raw SHA-256 bytes (not hex text and without a length prefix).
`optional(T)`: one byte 00 if absent, or 01 immediately followed by T if present.
Other presence bytes are invalid. Absent is distinct from a present zero value.

## Exact field order

| Order | Field | Encoding |
|---|---|---|
| 1 | domain | literal 14 bytes `AEGIS-EVENT-V1` |
| 2 | schema_version | u16, exactly 1 |
| 3 | run_id | string |
| 4 | event_id | string |
| 5 | parent_event_id | optional(string) |
| 6 | sequence | u64, >= 1 |
| 7 | observed_at_unix_nano | i64 |
| 8 | source_instance_id | optional(string) |
| 9 | source_monotonic_nano | optional(i64), nonnegative |
| 10 | source | u16 enum |
| 11 | kind | u16 enum |
| 12 | phase | u16 enum |
| 13 | input_hash | optional(digest) |
| 14 | output_hash | optional(digest) |
| 15 | payload_hash | optional(digest) |
| 16 | payload_size | u64 |
| 17 | capability_id | optional(string) |
| 18 | policy_decision | u16 enum |
| 19 | side_effect_class | u16 enum |
| 20 | replay_behavior | u16 enum |
| 21 | idempotency_key | optional(string) |
| 22 | attributes count | u32 |
| 23 | attributes | count pairs of string key then string value |

The literal prefix `AEGIS-EVENT-V1` is **14 bytes** (41 45 47 49 53 2d 45 56 45 4e 54 2d 56 31).

Attribute keys are unique and sorted lexicographically by unsigned UTF-8 bytes.
An empty/nil attribute map is encoded as count zero. Empty values are allowed.
No floats, nested attributes, implicit field defaults, or unknown required enums.
See [event schema](event-schema.md) for limits and all numeric enum assignments.

Neither `previous_event_hash` nor `event_hash` occurs in these bytes. Compute:

```text
SHA256(ASCII("AEGIS-CHAIN-V1") || previous_hash[32] || canonical_event_bytes)
```

The chain domain is 14 ASCII bytes. The predecessor of sequence 1 is 32 zero
bytes; later events must refer to the preceding accepted hash. Sequence/run/link
consistency across a log is a store/verifier responsibility. The current hash
function computes one link and is not a complete log verifier.

Golden files in testdata/canonical contain logical Events, expected canonical hex,
expected previous hash, and expected event hash. Tests must not regenerate expected
values. A separate Python standard-library implementation checks their bytes and
hashes. Future C implementations must consume the same vectors.

## Version two boundary

Version one remains frozen. The expanded kernel contract will use a distinct v2
encoding whose canonical bytes include the previous event hash and the new
source/process/correlation fields. Its proposed domains are `AEGIS-EVENT-V2` for
the byte layout and `AEGIS-EVENT-HASH-V2` for hashing. Record checksums, event
hashes, signatures, and JSON presentation remain outside the canonical bytes.

V2 uses the same primitive encodings as v1. Its exact field order is:

| Order | Field | Encoding |
|---|---|---|
| 1 | domain | literal 14 ASCII bytes `AEGIS-EVENT-V2` |
| 2 | encoding_version | u16, exactly 2 |
| 3 | schema_version | u16, exactly 2 |
| 4 | run_id | string |
| 5 | event_id | string |
| 6 | parent_event_id | optional(string) |
| 7 | source | u16 enum, retaining v1 assignments |
| 8 | source_instance_id | string |
| 9 | source_sequence | u64, >= 1 |
| 10 | recorder_sequence | u64, >= 1 |
| 11 | kind | u16 enum, retaining v1 assignments |
| 12 | phase | u16 enum, retaining v1 assignments |
| 13 | process_id | optional(u64), present value >= 1 |
| 14 | agent_id | optional(string) |
| 15 | source_monotonic_tick | optional(u64) |
| 16 | observed_at_unix_nano | i64 metadata |
| 17 | request_id | optional(string) |
| 18 | input_hash | optional(digest) |
| 19 | output_hash | optional(digest) |
| 20 | payload_hash | optional(digest) |
| 21 | payload_size | u64 |
| 22 | capability_id | optional(string) |
| 23 | policy_decision | u16 enum |
| 24 | side_effect_class | u16 enum |
| 25 | replay_behavior | u16 enum |
| 26 | idempotency_key | optional(string) |
| 27 | previous_event_hash | digest |
| 28 | attributes count | u32 |
| 29 | attributes | sorted string key/value pairs |

`source_instance_id` is required because source sequence and monotonic ticks have
meaning only inside one source lifetime. Source and recorder sequence start at one.
An absent payload hash requires size zero; a present hash may refer to a zero-byte
blob. Process ID is optional for events without a process and positive when present.

Compute:

```text
SHA256(ASCII("AEGIS-EVENT-HASH-V2") || canonical_event_v2)
```

V2 retains v1 limits for identifiers, optional strings, attributes, and payloads.
No v2 segment writer may be merged until independent Go/C/Python fixtures are
reviewed. Existing v1 fixtures are never regenerated to imitate v2.

The independent [C canonical-v2 checker](../scripts/c/README.md) now consumes
permanent bytes and verifies structural canonicality and domain-separated hashes
in host tests. RV64 compilation against preserved SBUnix headers produces a
relocatable object only. Target linking/execution, C encoding/segment checks and
the documented Go/C/Python writer acceptance remain incomplete; ADR 0006 stays
proposed. No fixture bytes or v1 format changed.
