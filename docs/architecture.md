# Architecture and invariants

Status: Milestone 2A signed sealing implemented for runtime format v1. Phase 0
design correction for cross-layer v2 is active. Service, replay, and kernel
enforcement remain future work. Supplied SBUnix source was inspected on November
13; kernel implementation still requires complete/pushed Phase 1A and source/
toolchain acceptance. See the [source intake](sbunix-source-audit.md).

The Go Flight Recorder will accept EventInput, validate it, store payloads by
SHA-256, assign authoritative fields, and append accepted Events. The Python agent
and its supplied data are untrusted. An eventual trusted proxy mediates model/tool
operations; AgentOS and a privileged audit reader contribute kernel observations.
The runtime does not make application-supplied observations trustworthy by hashing
them. Source enum values are labels, not authenticated source identities.

Authoritative state: complete events, referenced blobs, and signed sealed manifest.
Derived state: index.json, caches, summaries, and in-memory indexes. Index loss must
be recoverable from authoritative state alone. A sole recorder process owns a data
root. Cross-process writer safety is not claimed; deployment must prevent a second
writer until a tested exclusion mechanism exists.

Invariants:
1. Accepted sequences are contiguous from one within a run, under a per-run lock.
2. Parent ID denotes causality, not physical adjacency. The store requires
   a parent to be an already accepted event in that run; cross-run lineage is later.
3. Server time is human context, not monotonic ordering. Source-local monotonic
   time requires a source instance and cannot order across processes/restarts.
4. Equal logical fields produce equal canonical bytes regardless of JSON layout
   or attribute insertion order. Invalid input is rejected before hashing.
5. The previous hash is covered once, outside the canonical event bytes.
6. An acknowledgement follows durable blob publication and log synchronization.
7. Event ID retries compare client logical content, not newly assigned timestamps.
   Equal retries return the original event; unequal retries conflict.
8. Sealing freezes a run and signs an explicit logical manifest; no appends follow.
9. Only an incomplete terminal fragment is eligible for crash-tail truncation.
10. No irreversible effect is repeated automatically during future replay.

Standard libraries and file storage are the reference design. SQLite, protobuf,
React, distributed infrastructure, WASM, and OpenTelemetry are deliberately later.
No server, replay engine, or enforcement boundary is implemented. The manifest
signer and verifier are library APIs. The file store rescans authoritative state
before each append; this favors a small, auditable reference implementation over
throughput until measurements exist.

## Revised cross-layer boundary

The intended vertical path is:

```text
untrusted SBUnix process
  -> syscall/device enforcement using a process-bound capability
  -> bounded kernel event ring
  -> privileged reader and verified framed host channel
  -> Go host adapter
  -> canonical segmented recorder
  -> trusted proxy, replay engine, and CLI
```

SBUnix enforces only process identity, kernel-visible operations, host-channel
access, and source-supported resource budgets. A trusted Go proxy enforces
destinations, models, tools, approvals, request/token/tool/cost budgets, expiry,
revocation, rate limits, and idempotency. Kernel and proxy decisions are separate
events connected by run, process/agent, request, and causal identifiers.

No transport, process-table location, syscall hook, or budget counter is selected
until the actual SBUnix source is inspected. A host-generated `KERNEL` event label
is not evidence of kernel enforcement.

Event and storage v1 remain frozen and readable. The proposed cross-layer format is
version two, described by ADRs 0006 and 0007, so existing runs and vectors are not
silently reinterpreted.

The local v2 frame layer now also verifies ordered complete-run images across
segment boundaries, preserving global event-ID, source-sequence and backward
parent state. This read-only API does not yet implement the durable recorder path,
blob verification, checkpoint authentication or recovery. Permanent independent
Go/Python segment fixtures cover exact framing; v1 behavior remains unchanged.

The separate `verifyv2.Verify` filesystem reader discovers canonical numbered
segment files and verifies referenced blob sizes and digests under a configured
run directory. It ignores the disposable index, rejects symlinked authoritative
paths and mixed layouts, and refuses any signed-state marker until expected-key
v2 verification exists. It requires a quiescent tree and does not write, repair,
provide a snapshot, establish durability or authenticate an open terminal state.

`verifyv2.BuildIndex` reuses that complete verification before deriving disposable
schema-v2 event locations in memory. Locations include segment number and the
segment-local frame offset/length and event hash. It never reads or writes an
index file and returns no partial index on error. Cache publication and signed-state
rebuilding remain unfinished; cached hashes cannot act as trusted terminal anchors.

`segment.InspectTail` can now inspect supplied open-run images with an incomplete
final record and verify the retained prefix across all segments. It reports a
segment-local boundary without changing bytes. It supplies no filesystem repair,
blob/checkpoint validation or durability guarantee; the signed-state filesystem
rejection remains in force. Durable recovery still requires those checks and
exclusive writer ownership before synchronized repair.

The separate `verifyv2.InspectTail` filesystem API now combines canonical discovery,
read-only byte-image inspection and verification of blobs referenced by retained
complete records. It reports the final segment number and local retained/incomplete
byte counts without changing files. Shared discovery/blob checks preserve strict
layout and signed-state rejection. `Verify`/`BuildIndex` still reject truncation.
Inspection requires a quiescent exclusively owned tree and is neither a snapshot,
checkpoint authentication nor recovery authorization. Durable repair remains open.

The independent C complete-run checker now validates supplied ordered byte images
with global parent/ID/source state and segment-boundary continuity. Caller-owned
scratch bounds total records; comparisons are quadratic, with no heap/I/O or
partial count/hash on failure. This supplements Go/Python host format evidence;
it neither checks blobs/signatures nor establishes target execution or recorder
durability. See [C checker scope](../scripts/c/README.md#complete-runs).

The independent C tail inspector applies those run-history checks to the retained
prefix before an incomplete final record and returns a final-segment byte boundary
without input changes or I/O. Partial headers and complete corruption return no
report. It does not authenticate checkpoints, verify blob bytes or authorize repair;
see [tail inspector scope](../scripts/c/README.md#retained-tail-inspection).
