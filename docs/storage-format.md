# Local storage format (Milestones 1 and 2A)

The data root is `.aegis/` outside the repository by default, e.g.
`$HOME/.local/share/aegis/.aegis`. No credentials belong in this checkout.

```text
.aegis/
  keys/recorder.key             # raw 64-byte Ed25519 private key
  keys/recorder.pub             # raw 32-byte Ed25519 public key
  recorder.token                # future service milestone
  runs/<run-id>/events.jsonl
  runs/<run-id>/manifest.json   # authoritative after a successful seal
  runs/<run-id>/index.json
  blobs/sha256/<lowercase-sha256>
```

Directories use mode 0700 and private key/token/data files 0600 where supported.
Keys/tokens use cryptographic randomness and are never logged. Public key pinning
is independent of potentially modified run directories. One process is sole writer.

One accepted Event occupies exactly one newline-terminated JSON line. JSON is
presentation; hashes cover reconstructed canonical fields. Insignificant whitespace
that does not introduce a physical newline, and object-key ordering, preserve
logical verification. Field changes do not. Strict parsing rejects ambiguous
encodings. The implemented open-run verifier checks schema, contiguous sequence,
run identity, unique event IDs, backward causal parents, every link, and referenced
blob sizes/digests. The sealed verifier additionally checks the signed event count,
first and terminal anchors, referenced-blob set, completion state, and expected key.

The current library append transaction runs under an in-process per-run lock:
clone and validate; verify the authoritative run; resolve idempotency; publish the
payload; assign sequence/time; encode/hash; append a full line; synchronize the
log; best-effort replace the derived index; acknowledge. Authentication belongs to
the future service boundary. On ambiguous append/sync failure, the store stops
appends until explicit recovery. Index persistence failure cannot roll back a
durable event. Retry identity excludes server-assigned fields and compares payload
presence/digest/size plus every client-controlled field.

Blob publication: write a private temporary file, sync file, atomically publish by
content hash, sync containing directory. Verify an existing digest path before
reuse. New run files/directories require directory synchronization as well.
Filesystem/platform durability assumptions must be tested and documented before
claiming power-loss safety. Orphan blobs are acceptable; garbage collection is later.

`index.json` schema v1 contains its schema version, run ID, event count, terminal
hash, and ordered entries of sequence, event ID, byte offset, and line length.
It is a versioned replaceable cache, never read as authority during append or
verification. Deleting or corrupting it does not remove or invent event data;
rebuild scans and validates the log and blobs before atomically replacing it. A
sealed run uses `RebuildSealedIndex`, which authenticates the signed state against
the caller-supplied expected public key before replacing the index.

The store currently rescans the entire run and rehashes referenced blobs before
each append. This is deliberate reference behavior, not a scalability claim.
Unreferenced orphan blobs are ignored and garbage collection is deferred.

The recorder key pair is generated explicitly from cryptographic randomness and
published as one synchronized private directory. Existing or partial key state is
never silently replaced. The private key must have no group or world permission
bits. Public-key distribution, rotation, revocation, hardware protection, and
encrypted key storage remain future work.

`manifest.json` is authoritative after durable atomic publication during sealing.
It signs canonical logical fields rather than raw JSON and covers run identity,
event count, first and terminal hashes, the referenced payload set, completion
status, seal time, key fingerprint, and signature algorithm. Verification requires
an expected public key supplied outside the run directory. Once any manifest is
present, append and open-run recovery refuse to alter the run. Sealing/recovery
details are in the linked crash and signature specifications.

## Proposed storage format v2

Storage v1 remains readable. New cross-layer runs will use numbered binary segment
files rather than rewriting JSONL runs:

```text
data/runs/<run-id>/
  manifest.json
  events-000001.aegislog
  events-000002.aegislog
  blobs/sha256/<digest>
  checkpoints/<recorder-sequence>.checkpoint
data/index/aegis.db
```

Each segment has a versioned run-bound header. Each bounded record has a length,
canonical event v2 bytes, event hash, and CRC32C checksum. Only an incomplete final
record in the final open segment may be truncated; a complete invalid record is
corruption. Rotation rules and limits must be frozen before implementation.

The proposed exact segment v2 framing is:

```text
header =
  ASCII("AEGIS-SEGMENT-V2")       # 16 bytes
  u16(format_version = 2)
  string(run_id)
  u32(segment_number >= 1)
  u64(first_recorder_sequence >= 1)
  digest(previous_event_hash)
  i64(created_at_unix_nano)       # metadata only
  u32(crc32c(all prior header bytes))

record =
  u32(body_length)
  canonical_event_v2
  digest(event_hash)
  u32(crc32c(length prefix || body))
```

`body_length` is canonical length plus 32 hash bytes. Canonical event bytes are
limited to 128 KiB. Segments are limited to 16 MiB or 10,000 records, whichever
would be reached first; rotation happens before writing a record that would exceed
either limit. CRC32C uses the Castagnoli polynomial. Checksums are framing and
accidental-corruption detectors, not authentication.

The durability contract distinguishes application acceptance, userspace buffering,
OS write completion, file/directory synchronization, and inclusion in a signed
checkpoint. The implementation may claim only the strongest completed stage.

SQLite, if approved, is a disposable query index and never authoritative. It must
be rebuildable from segments, blobs, checkpoints, and manifests.

## Read-only v2 run verification (2026-10-29)

The frame codec and `segment.VerifyRun` operate on supplied byte images. They do
not enumerate files, trust an index, write, synchronize, repair, or verify blobs
or signatures. The caller supplies the expected run ID and all images in numbered
order; the verifier never sorts away ordering errors. A run starts with segment 1,
recorder sequence 1, and a zero predecessor. An empty run is one header-only
segment. An empty final segment is permitted after rotation; empty nonterminal
segments are rejected.

Every next header must name the same run and the next segment number, next
recorder sequence, and preceding terminal event hash. Event IDs are unique across
the entire run, and each parent must already exist earlier in that run. The
(source enum, source-instance ID) pair identifies source sequence state. Each
source begins at 1 in a complete run and continues contiguously despite segment
boundaries or intervening sources. Standalone `segment.Verify` permits arbitrary
positive first counters for continuation segments; it cannot validate missing
prior context.

All segments retain the 16 MiB and 10,000-record bounds. An incomplete nonterminal
segment is corruption; an incomplete final segment returns `ErrTruncated`. A
complete invalid record always returns `ErrCorrupt`. No partial verified result
is returned on error, and neither function performs recovery. A valid terminal
suffix can still be deleted without detection until the caller supplies a trusted
count/hash anchor. Blob checks, checkpoint validation, filesystem discovery and
synchronized recovery remain separate unfinished requirements.

[Permanent segment fixtures](../testdata/segment-v2/README.md) independently freeze
header/record bytes and exercise both complete runs and standalone continuation
frames. They do not establish filesystem durability or authenticity.
