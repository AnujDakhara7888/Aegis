# ADR 0007: Segmented append-only storage version two

Status: proposed, 2026-10-28.

## Context

Storage v1 uses strict JSONL and a replaceable JSON index. Cross-language kernel
ingestion requires canonical binary records, torn-write detection independent of
JSON parsing, segment rotation, and incremental signed checkpoints.

## Decision

Keep storage v1 readable. New v2 runs use numbered `.aegislog` segments with a
versioned run-bound header. Each bounded record contains a length, canonical event
v2 bytes, event hash, and CRC32C checksum. Only an incomplete final record in the
last open segment may be truncated. Complete invalid records fail closed.

Payloads remain content addressed. Synchronize the covered segments, blobs and
required directory entries before constructing and signing a checkpoint. Write
the complete signed envelope to a private temporary file, synchronize it,
atomically publish it without replacing conflicting state, synchronize the
checkpoint directory, then acknowledge. Never publish an unsigned checkpoint.
Any query index is disposable and rebuildable entirely from verified authority.
The proposed [checkpoint publication and recovery contract](../v2-checkpoint-contract.md)
defines prefix boundaries, immutable retries, uncertain failures and rollback
limits. Exact canonical bytes, fixtures and implementation are still required.

The proposed [append, blob and rotation contract](../v2-append-contract.md) defines
preflight limits, event-ID retries, complete-header publication, blob ordering and
uncertain-I/O obligations. It leaves writer APIs, staging/host primitives and fault
tests unfinished and does not waive independent Go/C/Python fixture acceptance.

## Consequences

The recorder must distinguish accepted, buffered, OS-written, synchronized, and
checkpoint-covered states. Existing JSONL runs are not rewritten in place.

## Local implementation evidence, 2026-10-29

The frame codec now has three permanent independently constructed Python/Go
fixtures, including a linked run and a standalone counter-boundary segment.
`VerifyRun` enforces complete-run header continuity, global event-ID uniqueness,
backward parents, and source sequences across segments without modifying images.
Only a final header-only segment is allowed; incomplete nonterminal images fail
as corruption. See [storage format](../storage-format.md) for exact semantics.
This ADR remains proposed: durable rotation, blobs, synchronized recovery,
rebuildable v2 index, signed checkpoints and C/toolchain acceptance are unfinished.

## Read-only filesystem evidence, 2026-10-30

`verifyv2.Verify` now discovers canonical positive numbered segment files, applies
the cross-segment verifier, and checks all referenced blob sizes and SHA-256 bytes.
It confines reads to a configured quiescent directory, rejects symlinked
authoritative paths, ignores the index and orphan blobs, and returns no partial
report or filesystem repair. Any signed-state marker is explicitly unsupported
rather than silently verified as open state. See the storage specification for
filename, layout and read-bound rules. This does not accept this ADR or bypass the
Go/C/Python writer gate; no v2 writer or blob publication is implemented.

## Read-only index derivation evidence, 2026-11-01

`verifyv2.BuildIndex` now derives deterministic schema-v2 event locations in memory
only after complete open-run filesystem and referenced-blob verification. Permanent
independent fixtures check segment-local offsets, complete frame lengths, event
IDs, sequences and hashes. An existing cache is neither read nor trusted, and
failures return no partial index. This is not durable index publication, signed
checkpoint verification, or acceptance of the proposed writer format. The ADR and
independent Go/C/Python writer gate remain unchanged.

## Read-only tail inspection evidence, 2026-11-02

`segment.InspectTail` now identifies an incomplete final record in supplied
open-run byte images and fully verifies the retained run prefix. It requires a
complete final header, rejects complete corruption and nonterminal truncation,
and returns no partial result on error. Permanent independent fixture offsets
check every byte-cut boundary. See [crash recovery](../crash-recovery.md) for the
precise scope. This does not implement filesystem repair, checkpoint bounds,
blob validation or synchronization, accept this ADR, or waive C/toolchain review.

## Read-only filesystem tail evidence, 2026-11-03

`verifyv2.InspectTail` now combines canonical filesystem discovery, byte-image tail
inspection and verification of blobs referenced by complete retained records.
It reports a final segment number and local retained/incomplete byte counts, with
no partial result on failure and no filesystem changes. Signed markers remain
unsupported even beside a partial record; strict verification/index building still
reject final truncation. See [crash recovery](../crash-recovery.md). This does not
implement durable repair, authenticate checkpoint bounds, accept this ADR or waive
the independent C/toolchain writer prerequisite.

## Independent C framing preparation, 2026-11-25

The [C frame decoders](../../scripts/c/README.md#segment-frames) independently
check header magic/version/IDs/counters/CRC32C and record lengths/CRC32C/canonical
bytes/stored hashes on the host. Permanent fixtures, every truncation and bit
mutation, repaired-checksum attacks and exact consumed lengths are tested without
fixture changes. These are individual-frame checks; whole-segment limits, run
binding/history, target execution and complete C segment acceptance are unfinished.
The ADR remains proposed and the independent target writer prerequisite is unchanged.

## Independent C whole-segment preparation, 2026-11-26

The [whole-segment checker](../../scripts/c/README.md#whole-segments) now validates
internal run/sequence/hash continuity, ID uniqueness, source continuity and exact
segment limits using caller-bounded scratch. Permanent bytes/cuts, repaired-history
attacks, partial tails, counter/capacity exhaustion and both exact limits pass host
tests and sanitizers. Both cores compile against preserved SBUnix RV64 headers,
still requiring linkage. Cross-segment/parent/blob/signed-state checks and target
execution are not implemented by this section. This ADR remains proposed and the
independent target C writer prerequisite stays closed.


## Independent C complete-run preparation, 2026-11-29

The [C run checker](../../scripts/c/README.md#complete-runs) now verifies expected
run/header continuity and global IDs, backward parents and source lifetimes across
supplied ordered images. Host frozen-byte, partition, semantic-attack, truncation,
capacity and exact-limit checks supplement single-segment tests. No format/fixture
was changed. Target linking/execution, blob/signature verification and durability
are not established by this section; this ADR remains proposed and the independent
target C writer prerequisite stays closed.

## Independent C tail-inspection preparation, 2026-11-30

The [C tail inspector](../../scripts/c/README.md#retained-tail-inspection) now
reports a verified retained count/hash and final-segment byte boundary before an
incomplete final record. Permanent-byte cuts and adversarial/capacity/exact-limit
host tests preserve strict corruption checks and zero failure outputs. No frozen
bytes changed. Inspection does not authorize repair, verify blobs/checkpoints,
establish target execution or durability, accept this ADR or open the independent
target C writer prerequisite.
