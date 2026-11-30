# Open-run crash recovery (implemented in Milestone 1)

The file-backed store implements the following behavior for unsealed runs:

| Failure boundary | Required recovery |
|---|---|
| Before blob publication | Remove/ignore temp file; no accepted event |
| After durable blob, before log append | Orphan blob allowed |
| During final JSON write | Inspect terminal fragment under exclusive writer ownership |
| After complete line, before fsync/ack | Valid event may exist; retry must find same event ID |
| After fsync, before response | Event is durable; identical retry returns original |
| During index update | Ignore/rebuild derived index |
| During manifest publication | Retry verifies and returns a valid published manifest; invalid state fails closed |

Scan complete newline-delimited records and validate every one. Never skip a bad
middle line. A newline-terminated malformed record is corruption, even at the tail.
For a final fragment without newline, first distinguish syntactically complete JSON
from a genuinely unfinished token/container. Complete JSON with invalid schema,
hash, UTF-8, or unknown fields is corruption and must not be discarded. A complete
valid terminal Event is retained, its newline restored and synchronized. A fragment
that is malformed rather than truncated (e.g. an illegal token) is corruption.
Only a parser-confirmed incomplete final fragment may be truncated to the last
validated boundary. Truncation and repaired delimiters must be synchronized.

A sealed run is immutable: never repair or truncate a manifest-covered log; fail
verification if count, terminal anchor, blobs or signature disagree. A removed
manifest cannot be reliably detected by purely local open-run state: callers
expecting a sealed run must require a signed manifest and a trusted key. Whole-run
deletion needs an external inventory/anchor, which is out of scope.

Fault injection must exercise partial writes, write/sync failures and lost responses.
A successful acknowledgement must never refer to an event absent after supported
recovery. A failed request may nevertheless have committed; retries resolve this.
Process-crash tests are not proof of power-loss durability on all filesystems.

The tests inject partial append, log synchronization failure, derived-index failure,
ambiguous manifest publication, and response loss after successful synchronization.
They also construct incomplete, complete-without-newline, complete-invalid, and
malformed tails. Actual power-loss testing and filesystem-specific durability
characterization remain future work.

## Version two recovery requirements

Segment v2 recovery uses record length and checksum framing rather than JSON parse
classification. Recovery may truncate only an incomplete final record in the last
open segment. A complete record with an invalid checksum, schema, event hash,
predecessor, run binding, or sequence is preserved and reported as corruption.

The proposed [append, blob and rotation contract](v2-append-contract.md) defines
uncertain publication, complete unacknowledged frames and reuse of a valid empty
rotated segment. Its failure matrix remains a future writer-test obligation;
current readers do not establish synchronization or authorize repair.

Signed checkpoints are atomically published after their covered segment state is
synchronized. Signing must precede publication of the complete checkpoint envelope;
file and checkpoint-directory synchronization precede its acknowledgement. See the
proposed [checkpoint contract](v2-checkpoint-contract.md) for exact prefix boundaries,
uncertain-publication retries, retained valid suffixes and trusted-receipt rollback
bounds. This is design work; signed-state verification and repair remain absent.
Recovery must classify side-effect operations as safe retry,
reconciliation required, compensation/human intervention, or permanent failure;
it must never blindly repeat an unknown irreversible dispatch.

### Read-only v2 tail inspection (2026-11-02)

`segment.InspectTail(expectedRunID, images)` inspects ordered open-run byte images
without changing them. On success it returns fully verified retained segments,
the retained byte boundary within the final segment, and the byte count of an
incomplete final record fragment. A complete run returns zero incomplete bytes.
The caller must keep input images quiescent throughout inspection.

The final header must be complete and valid; partial headers return `ErrTruncated`
with no inspection result. The inspector scans record framing, stops only at an
incomplete final record, and applies complete-run verification to the retained
prefix. Thus an invalid earlier event, cross-segment parent/source/sequence/link
failure, complete corrupt record, nonterminal truncation or exceeded segment limit
returns an error and no partial result. A fragment after 10,000 complete records
is corruption, because an append should have rotated before starting it. A valid
header-only final segment remains allowed. No new bytes or fixture values change.

This result is not permission to truncate a file. It does not discover filesystem
state, check referenced blobs, authenticate checkpoints or establish durability.
Future recovery must verify blobs and expected-key checkpoint bounds under
exclusive writer ownership before any repair, then synchronize changes before
acknowledgement. Signed-state files remain unsupported by `verifyv2.Verify` and
`BuildIndex`. Incomplete bytes do not prove a process crash, and a valid deleted
suffix still needs a separately trusted anchor to detect. The filesystem writer,
repair operations and partial-write/sync/response-loss tests remain unfinished.

### Read-only filesystem inspection (2026-11-03)

`verifyv2.InspectTail(runDir, expectedRunID)` now discovers numbered segments,
inspects their retained prefix and verifies every blob referenced by its complete
records before returning a segment number, retained local boundary and incomplete
byte count. References in incomplete bytes have no authority. Any retained blob
failure, complete corruption or nonterminal truncation returns no partial result.
Partial final headers are refused. Any manifest/checkpoints marker returns
`ErrUnsupportedState` even beside an incomplete record, so signed state cannot
silently fall back to open-run inspection. Strict verification/index building still
reject final truncation.

The caller must keep the directory quiescent under exclusive writer ownership.
Inspection changes no files and cannot authorize truncation, authenticate checkpoint
bounds, establish durability or prove that a crash caused the incomplete bytes.
A later repair must still check trusted checkpoint bounds and synchronize changes.
Durable recovery and its I/O fault tests remain unfinished.

### Independent C byte-image inspection (2026-11-30)

`aegis_inspect_tail_v2` independently checks retained cross-segment history and
reports its count/hash and final-segment retained/incomplete byte counts. It
requires a complete final header and refuses complete corruption, nonterminal
truncation and over-limit segments, including a fragment after 10,000 records.
Failures return zero report fields; inputs are unchanged. Caller scratch bounds
complete retained records, so an incomplete fragment needs no extra entry. See
[C API and host checks](../scripts/c/README.md#retained-tail-inspection).

This adds no filesystem repair, blob verification, signed-checkpoint authentication
or synchronization. Host tests and RV64 compilation are preparatory; target
execution and the v2 writer prerequisite remain incomplete. Recovery must still
verify blobs and trusted checkpoint bounds under exclusive ownership before repair.
