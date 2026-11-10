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

The proposed [checkpoint publication and recovery contract](v2-checkpoint-contract.md)
requires synchronization of covered history before signing and publication of a
complete signed envelope before checkpoint acknowledgement. It defines exact
logical prefix boundaries, immutable retry identity, uncertain-publication handling
and trusted-receipt rollback bounds. Canonical checkpoint bytes and independent
fixtures remain unfinished; no signed-state reader or writer is implemented.

The durability contract distinguishes application acceptance, userspace buffering,
OS write completion, file/directory synchronization, and inclusion in a signed
checkpoint. The implementation may claim only the strongest completed stage.

The proposed [append, blob and rotation contract](v2-append-contract.md) defines
retry identity, exact preflight limits, no-clobber publication, synchronization
order and failure/reopen obligations. It preserves the existing reader bounds;
writer APIs, staging/host primitives and fault tests remain unimplemented.

SQLite, if approved, is a disposable query index and never authoritative. It must
be rebuildable from segments, blobs, checkpoints, and manifests.

## Read-only v2 run verification (2026-10-29)

### V2 reader fuzz validation (2026-11-04)

`make fuzz-v2` runs four native Go fuzz targets for 10 seconds each with two
workers per target. `FUZZTIME` and `FUZZPARALLEL` override those defaults; each
target has a two-minute test timeout. For example:

```sh
GOCACHE=/tmp/aegis-go-build-cache make fuzz-v2 FUZZTIME=15s
```

The seeds read permanent canonical-v2 and segment-v2 bytes without regenerating
fixtures. All seeds run under ordinary `go test`, including race detection.
Mutation fuzzing exercises these properties:

- Canonical decoding returns a valid event that reproduces exactly the input,
  or an error with a zero event. Trailing bytes are not accepted.
- Header and record decoders return bounded consumed lengths and reproduce exactly
  that prefix, or a classified error with zero value/length. Inputs remain unchanged.
  Records are checked both raw and with a refreshed CRC32C on a separate candidate
  so mutations also reach canonical parsing and event-hash validation.
- Complete-run verification agrees with tail inspection. Every reported retained
  prefix strictly verifies and re-encodes to all retained bytes with exact local
  record locations. An excluded suffix must be an incomplete record, and strict
  verification must report truncation. Both APIs preserve input images and return
  no partial results on error. The harness supplies at most three ordered images,
  seeding populated, header-only and incomplete final segments from run fixtures.

Bounded mutation runs are regression evidence, not exhaustive verification, an
independent C implementation, filesystem fault injection, kernel acceptance or a
durability/authentication claim. Any discovered failing corpus must be retained
as regression evidence and investigated before a checkpoint passes. Native Go
stores non-failing exploratory corpus entries in its local build cache; these do
not replace permanent independent fixtures. The writer gate remains unchanged.

### Complete-run contract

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
complete invalid record always returns `ErrCorrupt`. Strict complete-run verification
checks retained global history before classifying an incomplete final record: a
partial suffix cannot hide a complete invalid parent, duplicate ID or source
sequence. Standalone segment verification lacks that whole-run context.
No partial verified result is returned on error, and neither function performs recovery. A valid terminal
suffix can still be deleted without detection until the caller supplies a trusted
count/hash anchor. Blob checks, checkpoint validation, filesystem discovery and
synchronized recovery remain separate unfinished requirements.

The November 5 reader acceptance tests additionally exercise valid generated
images at exactly each limit through filesystem verification, index derivation
and tail inspection. They check a correctly linked next segment and segment-local
index offsets, an incomplete final CRC within the limits, and rejection of both
complete and incomplete over-limit data with no partial results or file changes.
These stress tests supplement permanent independent fixtures. They do not
implement writer rotation, synchronized recovery or independent C acceptance.

[Permanent segment fixtures](../testdata/segment-v2/README.md) independently freeze
header/record bytes and exercise both complete runs and standalone continuation
frames. They do not establish filesystem durability or authenticity.

## Read-only v2 filesystem verification (2026-10-30)

`verifyv2.Verify(runDir, expectedRunID)` reads a caller-selected, quiescent run
directory. It discovers segment images and calls `segment.VerifyRun`, then checks
every referenced blob. It never creates, writes, synchronizes, truncates or repairs
a file. The caller must hold exclusive writer ownership for the whole operation;
there is no atomic filesystem snapshot or cross-process locking.

Segment names are exactly `events-%06d.aegislog` for positive u32 numbers: six
decimal digits minimum, increasing to ten digits when needed. Alternate padding,
signs, zero, overflow, suffixes, missing numbers and filename/header disagreement
fail closed. Discovery sorts by numeric segment number, then requires contiguous
numbers from one. An empty run still requires its first complete header. Unknown
top-level entries, including v1 `events.jsonl` and temporary segment files, are
rejected rather than silently skipped. The only other accepted open-run entries
are `blobs` and `index.json`; the index is never opened or trusted.

Any `manifest.json` or `checkpoints` entry, including an empty directory, malformed
file or dangling symlink, returns `ErrUnsupportedState`. This API must not silently
verify signed state as an unauthenticated open run. Expected-key v2 verification
and a signed-checkpoint format remain unfinished.

Referenced blobs live at `runDir/blobs/sha256/<lowercase-hex-digest>`. Each must be
a regular file with the exact recorded byte count and SHA-256. Repeated references
are verified once, but conflicting sizes for one digest are corruption. A present
empty payload requires its empty blob; an absent payload requires no blob. Orphan
blobs are ignored. Blob publication and synchronization are still unimplemented.

The November 8 reader acceptance tests exercise six distinct binary blobs across
one, four and eight segments, including empty/absent/shared references, 32 KiB
boundaries and the 1 MiB payload limit. Every referenced blob remains mandatory
beside an incomplete final record. Missing, same-size changed, short and long
blobs fail without partial results or file changes; caches and orphan blobs do
not affect verification. These generated stress tests supplement independent
fixtures and establish no writer, publication, synchronization or recovery claim.

The configured `runDir` is trusted. Segment files must not be symlinks. For
referenced blobs, the `blobs` and `sha256` path components and the blob files must
not be symlinks; directories and special files cannot substitute for regular files.
`os.Root` confines reads
to the selected directory tree. Type and file-identity checks assume the tree is
quiescent and do not defend against a concurrently hostile host, mount changes or
hard-linked content being rewritten elsewhere.

Each segment read is bounded by 16 MiB, and each blob read by its validated size
plus one byte. The reference verifier retains all segment images and decoded
records in memory; it has no whole-run memory or performance claim. Failures return
no partial report. Incomplete nonterminal segments are corruption; incomplete
final data returns `ErrTruncated` unchanged. Successful verification reports the
event count, terminal hash, segment offsets and distinct referenced-blob count.
It does not authenticate that terminal state, prove durability, or detect removal
of a valid terminal suffix or whole run without an external anchor/inventory.

## Read-only v2 index derivation (2026-11-01)

`verifyv2.BuildIndex(runDir, expectedRunID)` first performs the complete filesystem,
segment and referenced-blob verification above, then derives an index in memory.
It does not read, create, replace or synchronize `index.json`. Any verification
error returns a zero index without partial entries, including final truncation,
missing/replaced blobs and unsupported signed state. The same trusted directory,
quiescent-tree and exclusive-writer preconditions apply throughout the call.

The disposable JSON representation has `schema_version` exactly 2, `run_id`,
`event_count`, `terminal_event_hash` and `entries`. Each entry has `sequence`
(recorder sequence), `event_id`, `segment_number`, `offset`, `length` and
`event_hash`. Digests use lowercase SHA-256 hex. Entries follow recorder sequence
order. Offsets are zero-based bytes within the named canonical segment; lengths
include the complete u32 length prefix, body and CRC32C. They never refer to a
global concatenation of segments. An empty run has zero count/hash and `entries`
as an empty array. A header-only final segment contributes no entry.

Go `encoding/json` serializes this map-free structure deterministically. These
bytes are disposable presentation, not canonical signing bytes or a frozen
authoritative format. V1 index schema and all permanent fixtures are unchanged.
An existing absent, malformed, forged, stale or symlinked index has no influence
on the result. A valid cached index cannot excuse a changed blob or segment.

The derived terminal hash does not authenticate open state or detect valid suffix
deletion. A later index consumer must revalidate authoritative state before using
cached locations; this builder supplies neither a filesystem snapshot nor an
authenticated lookup API. Durable atomic index publication, signed-state index
rebuilds and SQLite remain unfinished. This read-only section does not waive the
independent Go/C/Python acceptance prerequisite for a v2 segment writer.

## Read-only v2 tail inspection (2026-11-02)

`segment.InspectTail` accepts ordered open-run byte images and reports a verified
retained prefix plus a segment-local byte boundary and incomplete-tail byte count.
It accepts only an incomplete final record after a complete valid header, subject
to existing byte/record limits. Complete corruption, invalid retained semantics
and nonterminal truncation fail without a partial result. See
[crash recovery](crash-recovery.md) for the exact contract and required checks
before any future repair. No filesystem data is changed or synchronized; blobs,
signed checkpoint bounds and durable recovery remain outside this byte-image API.

## Read-only v2 filesystem tail inspection (2026-11-03)

`verifyv2.InspectTail(runDir, expectedRunID)` uses the same discovery, confinement,
numbering and signed-state rejection as strict filesystem verification. It applies
`segment.InspectTail` to the images, then verifies every blob referenced by the
retained complete records before returning anything. A payload hash inside an
incomplete record is not an authoritative reference; its blob may be absent.
Missing, replaced or conflicting blobs of complete retained records fail closed.
The cache and orphan blobs remain ignored.

The result contains the verified retained `Report`, final segment number,
segment-local retained byte boundary and incomplete byte count. A complete run
returns the same report as strict verification and zero incomplete bytes. Partial
headers, complete corruption and nonterminal truncation return no partial result.
Any manifest/checkpoints entry is refused even beside an incomplete record.
`Verify` and `BuildIndex` retain their strict final-truncation errors.

This API performs no filesystem mutation, synchronization or recovery. Its result
is not permission to truncate. The same quiescent-tree, exclusive-writer, trusted
run-directory and whole-run-memory limits apply; inspection is not a snapshot,
authenticated checkpoint or evidence of a crash. Valid suffix deletion remains
undetectable. Future repair still requires verified expected-key checkpoint bounds
and synchronized changes. No writer acceptance prerequisite is waived.
