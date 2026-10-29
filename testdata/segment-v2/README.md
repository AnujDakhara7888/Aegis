# Permanent segment v2 fixtures

These three fixtures freeze exact header and complete segment bytes, record event
hashes, segment-local offsets, and framed lengths. They were constructed with the
independent Python event encoder and bitwise CRC32C implementation in
[scripts/test_segment_vectors.py](../../scripts/test_segment_vectors.py), without
calling Go. Go encoding and decoding must reproduce them. Python checks exact
bytes and hashes and checks its CRC32C against the standard `123456789` answer
`e3069283`. Tests never regenerate expected values.

- `01-empty-run.json`: one header-only initial segment with zero predecessor.
- `02-linked-run.json`: three events across two populated segments and a final
  header-only segment. It covers backward cross-segment parents, interleaved
  sources, a resumed source sequence, UTF-8 attribute ordering, an empty payload
  reference, signed creation-time extremes, and zero optional monotonic tick.
- `03-boundary-segment.json`: a standalone continuation segment at maximal u32/u64
  counters, maximal run-ID length, and minimal i64 creation time. Its event is the
  existing canonical-v2 boundary vector. It is not a complete run: its initial
  counters, predecessor, source history, and parent require prior context.

The `scope` field distinguishes complete-run fixtures (`run`) from isolated frame
fixtures (`segment`). Offsets include the header and are local to each segment.
Payload references are framing examples; these files supply no blob store, kernel
source evidence, signed checkpoint, or durability evidence. Source labels describe
fixture content only. A source-specific C checker remains required before kernel
bridge acceptance. Incompatible byte changes require a new format version and ADR;
these fixtures and the earlier v1/v2 event fixtures are permanent.
