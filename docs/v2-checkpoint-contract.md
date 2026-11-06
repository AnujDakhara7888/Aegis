# Proposed v2 checkpoint publication and recovery contract

Status: design only, 2026-11-06. Part of the incomplete Phase 1A recorder work.
No checkpoint codec, signer, publisher, expected-key verifier or recovery writer
is implemented. ADR 0007 remains proposed. This contract does not accept a binary
layout or waive independent Go/C/Python fixture review on the supplied SBUnix
toolchain. All existing v1/v2 formats and permanent fixtures remain unchanged.

## Authority and signed scope

A checkpoint authenticates a complete event prefix relative to a separately
configured expected recorder public key. It does not seal the run: later appends
are permitted. A final manifest is a separate immutable completion statement.
Neither an index nor a public key discovered beside the run supplies trust.

Before implementation, the canonical checkpoint specification and independent
fixtures must fix every byte, domain, width, limit, algorithm and validation rule
for these signed logical fields:

| Field | Required meaning |
|---|---|
| Checkpoint and event schema versions | Explicit versions; no interpretation as a v1 manifest |
| Run ID | Exact expected run binding |
| Event count | Last covered recorder sequence, or zero for the empty run |
| First and terminal event hashes | Actual prefix anchors; both zero only for an empty prefix |
| Referenced-blob-set commitment | Deterministic deduplicated payload references in the covered prefix, including present empty payloads |
| Covered segment number and exclusive end offset | Canonical segment-local complete-record boundary, as defined below |
| Recorder checkpoint time | Signed metadata, without a trusted-time claim |
| Expected-key fingerprint and signature algorithm | Match the caller's pinned key and the specified algorithm |

The signature covers all these fields under a checkpoint-specific domain, distinct
from event hashes and final manifests. Sign canonical logical bytes, never raw JSON.
The exact domain and blob-set encoding must be specified and independently checked
before any checkpoint bytes are accepted; v1 signing bytes are not reused silently.
The checkpoint envelope includes the signature before it is published.

The commitment covers logical event history and referenced payloads. It does not
authenticate all physical segment bytes, header creation times, orphan blobs,
cache contents or later records. Header/framing validation is still required.
No checkpoint proves event truth, capture completeness or recorder honesty.

## Prefix boundary and identity

For a nonempty prefix, the boundary is immediately after the complete CRC32C of
its last event, in the segment containing that event. A later header-only rotated
segment does not move the checkpoint boundary. For an empty prefix, use the end
of the complete first segment header. No length prefix, event body or checksum may
straddle a checkpoint boundary. Earlier segments must be complete and valid.

The path is `checkpoints/<event-count>.checkpoint`, using canonical unsigned
decimal with no padding or sign; zero is allowed only for the empty prefix.
The filename count must equal the signed count. One count names one immutable
checkpoint. Do not re-sign or replace it to update time, key, presentation or a
rotation boundary. A retry returns the existing checkpoint only after verifying
its signature, requested prefix and referenced blobs. Conflicting or malformed
existing state fails closed. Key rotation requires a separate future contract.

An expected-key verifier must validate every supplied checkpoint, its filename,
signature and exact prefix, not simply pick the largest filename. Later counts
must extend earlier authenticated prefixes of the same run and key. Missing,
malformed, conflicting, symlinked or nonregular authoritative objects must never
trigger fallback to unauthenticated open-run verification. Query indexes cannot
hide or repair such failures.

## Durable publication transaction

One recorder process owns the root. Hold the same per-run lock as append,
rotation, recovery and sealing throughout the operation. Cross-process exclusion
is still a deployment precondition, not an implemented guarantee.

1. Validate authoritative segment state and all referenced blobs; resolve an
   existing checkpoint retry before generating a new checkpoint time/signature.
   Refuse complete corruption and unresolved append/publication failures.
2. Establish synchronization of every covered blob, segment and required parent
   directory entry. Previously completed synchronization may be relied on only
   when the recorder has established it; readable bytes alone are insufficient.
   A newly created `checkpoints` directory also requires parent-directory sync.
3. Construct canonical fields for the synchronized prefix, sign in memory and
   verify the result against the expected key. No unsigned checkpoint may become
   an authoritative numbered checkpoint file.
4. Write the complete signed envelope to a private temporary file in the
   checkpoint directory using bounded full-write handling, then synchronize it.
5. Atomically publish the complete file at the canonical path without replacing
   a different existing checkpoint; synchronize the checkpoint directory.
   The exact no-clobber mechanism must be selected and tested on supported hosts.
6. Only then return the checkpoint receipt. Derived-index publication cannot
   turn an unsynchronized checkpoint into success or undo a durable checkpoint.

Signing follows synchronization of the covered history and precedes publication
of the checkpoint. Publishing a file and signing it afterward exposes an unsigned
authoritative object and is prohibited. An atomic rename alone does not establish
directory durability. All staging files must have a reserved noncanonical naming
rule before the publisher is implemented; no current reader behavior is relaxed.

## Failure and retry obligations

| Failure boundary | Required outcome and future fault test |
|---|---|
| Covered blob/segment/directory sync fails | No new checkpoint publication or successful receipt; stop mutation until explicit reconciliation |
| Signing or self-verification fails | No numbered checkpoint is published |
| Temporary write is short, interrupted or fails | No partial numbered checkpoint; cleanup or quarantine only recorder-owned staging files |
| Temporary-file sync fails | No successful receipt or publication of that candidate |
| Publication outcome is ambiguous | Do not overwrite or generate another statement; inspect and authenticate the existing result under the lock |
| Checkpoint-directory sync fails | Return an uncertain failure, even if the file is visible; re-establish file/directory synchronization before a successful retry |
| Durable publication succeeds but response is lost | Identical retry verifies and returns the original signed checkpoint without changing time or signature |
| Derived-index update fails | Preserve the checkpoint; rebuild the cache from verified authority |
| Published checkpoint is malformed or conflicts | Preserve evidence and fail; never delete it to resume open-run operation |

Fault tests must reopen through an independent verifier after every injected
boundary. A failed operation may have committed; a successful receipt must name a
checkpoint and prefix retained after supported recovery. Process-level injection
does not establish universal filesystem or physical power-loss behavior.

## Recovery and rollback bounds

Recovery requires expected-key verification of checkpoint-covered prefixes and
their blobs before any mutation. Only an incomplete record in the final open
segment, strictly after all authenticated boundaries, may be removed. A partial
header, complete invalid record, missing covered segment/blob, boundary inside a
record, short covered segment or count/hash disagreement fails without repair.
Retain every complete valid record after the latest checkpoint; being outside a
checkpoint does not make a valid event disposable. Synchronize any permitted
truncation and required directory changes before resuming acknowledgements.

A valid old checkpoint can be replayed together with its old valid prefix. The
largest checkpoint remaining on disk is not proof that it was the latest one.
Callers requiring rollback detection must retain a trusted receipt outside the
mutable run tree, binding the run, count and exact signed checkpoint identity.
Verification must require that checkpoint and reject its absence or disagreement.
Without such a receipt/inventory, deletion of newer checkpoints, all checkpoints,
or the whole run remains undetectable. Same-host storage alone does not supply an
independent witness or a hostile-host guarantee; transparency remains Phase 6.

## Acceptance still required

- Freeze canonical checkpoint/envelope/blob-set bytes and malformed/boundary
  fixtures with independent implementations; complete the existing C/toolchain gate.
- Implement expected-key verification for empty and populated prefixes, shared
  blobs, rotated segments and a header-only final segment. Test run/key/schema/
  signature/count/hash/blob/boundary/filename substitutions and zero results on error.
- Implement the publication transaction and every failure/retry case above,
  including concurrent append/checkpoint/seal calls under the same lock.
- Test valid complete suffix retention, allowed incomplete-tail repair after the
  anchor, forbidden repair within covered state, and trusted-receipt rollback
  detection. Explicitly test the unpinned rollback limitation.
- Rebuild signed-state indexes only after authenticating authority; test forged
  caches and interrupted replacement without altering signed state.

These are future acceptance obligations, not passing-test claims. Current
`verifyv2.Verify`, `BuildIndex` and `InspectTail` continue to reject every
`checkpoints` or `manifest.json` entry with `ErrUnsupportedState`.
