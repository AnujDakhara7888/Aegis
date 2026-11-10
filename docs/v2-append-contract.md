# Proposed v2 append, blob and rotation contract

Status: design only, 2026-11-09. Phase 1A is incomplete. No v2 writer,
blob publisher, rotation or durable recovery is implemented by this document.
ADR 0007 remains proposed; independent Go/C/Python fixture acceptance on the
actual supplied SBUnix toolchain remains a prerequisite for the writer.
Existing bytes, reader limits, v1 support and permanent fixtures are unchanged.

## Ownership and retry identity

One recorder process owns the data root. Append, rotation, recovery, checkpoint
and sealing operations use the same per-run lock. Cross-process exclusion and a
quiescent tree are deployment preconditions until separately implemented.
Clone caller-owned data before durable work. A source label does not authenticate
the caller; producer authentication belongs to the future verified bridge.

The proposed append API must distinguish producer-supplied logical fields from
recorder-assigned run binding, recorder sequence, observation time and predecessor
hash. Resolve retries by event ID within the verified run before allocating new
recorder metadata or rotating. Equal retries compare every producer-supplied field,
including source identity/sequence, parent, process/correlation fields, attributes
and payload presence/size/digest. Return the original recorded event and location;
do not refresh its time, append another event or consume another sequence.
An unequal retry conflicts without mutation. New IDs must satisfy backward-parent
and source-continuity rules; identical retries must not be rejected merely because
their source sequence is already present. API details and tests remain required.

A retry cannot turn visible but unsynchronized state into a successful receipt.
After an uncertain mutation or reopen, independently verify authority and establish
the required synchronization before acknowledging an existing event. Never infer
durability from an index, file presence or a successful read.

## Bounded rotation decision

Fully validate and encode the candidate before modifying the active segment.
Let `B` be the complete active image size including its header, `N` its complete
record count and `L` the full candidate frame length including length and CRC32C.
Reject an invalid/oversized record before durable work. Under the existing reader
limits a candidate fits exactly when:

```text
N < 10_000 and L <= (16 * 1024 * 1024) - B
```

First require `0 <= B <= 16 MiB`; use checked arithmetic, not an overflowing
`B + L`. Equality at the byte limit and the 10,000th record remain valid, matching
the existing format and reader boundary tests. Rotate before starting a candidate
that would exceed either limit. No record may straddle files, and no padding or
partial next record may be added after a limit has been reached.

A new run publishes a complete segment-1 header with first recorder sequence 1
and a zero predecessor. Rotation publishes only the next consecutive segment
number; its header binds the same run, next recorder sequence and actual previous
terminal hash. Check segment-number and recorder/source-sequence exhaustion
without wraparound before mutation. Rotation never resets source state.
Exhaustion applies when an increment is needed: a maximum-numbered active segment
may still accept a fitting frame, and an equal event-ID retry needs no increment.

Do not rotate a header-only active segment. If a frame cannot fit beside its
header, reject it rather than creating empty intermediate segments. A successfully
published empty final segment is valid and must be reused on retry/reopen. The
previous nonempty segment remains byte-for-byte unchanged. Header creation time
is metadata, not an ordering or trusted-time signal.

## Blob and header publication

For a present payload, compute the lowercase SHA-256 name and exact size from
owned bytes, and require agreement with the candidate event. Absent payloads
create no blob; present empty payloads require the empty-digest zero-byte blob.
Verify an existing digest path by exact size/hash before reuse; reject symlinks,
nonregular objects and conflicting content without replacing or deleting them.

Stage a new blob privately on the same filesystem as its destination. Handle
short writes until complete; a zero-progress write is an error. Synchronize the
complete file, atomically publish without overwriting existing authority, then
synchronize its containing directory and every newly created parent entry needed
to reach it. A name collision requires verification of the existing destination,
never blind replacement. A verified readable destination still needs established
synchronization before an append can acknowledge it. Orphan blobs are permitted;
garbage collection and hard-link/hostile-host defenses are outside this contract.

Publish an initial or rotated header similarly: stage the entire encoded header,
synchronize it, atomically install it at the canonical numbered name without
clobbering an existing entry, then synchronize the run directory before appending
the candidate. Reconcile an existing canonical destination against the verified
history; never delete it and create the number again. An unexpected, partial,
invalid or conflicting header fails closed with evidence preserved.
Creating a run also requires synchronization of its new parent-directory entry;
synchronizing the run directory alone does not make the run reachable durably.

The staging namespace, no-clobber host primitive and cleanup ownership rules must
be selected and tested before implementation. Staging must not leave temporary
top-level entries in an otherwise readable run: current discovery rejects unknown
entries. Possible staging outside the run requires a same-filesystem guarantee.
This design does not authorize relaxing discovery or automatically removing
unrecognized files. No partially written header may become a canonical segment.

## Append transaction and acknowledgement

Under the per-run lock:

1. Refuse sealed, corrupt, unsupported signed or unresolved uncertain state.
   Verify segments and referenced blobs; resolve event-ID retries as above.
2. Validate the new event against complete run history, assign candidate recorder
   fields, encode its frame and check counters/rotation without mutation.
3. Publish/synchronize any payload and required directory entries.
4. If needed, synchronize the previous segment and publish/synchronize the next
   complete header. An orphan blob or valid empty final segment is acceptable if
   the operation fails before its record starts.
5. Append the complete frame at the verified active end with bounded full-write
   handling. Never overwrite an accepted frame or continue after uncertain I/O.
6. Synchronize the active segment and any required new directory entries. Only
   after all authoritative dependencies are synchronized may a receipt succeed.
7. A disposable-index failure cannot undo or hide the durable event. Rebuild from
   verified authority; index publication details remain separately unfinished.

The ordinary append receipt establishes recorder storage durability under the
tested host assumptions, not signed checkpoint coverage, a proxy effect, or
universal exactly-once execution. Checkpoints use the separate
[checkpoint contract](v2-checkpoint-contract.md).

## Failure obligations and future acceptance

| Injected boundary | Required verification and retry outcome |
|---|---|
| Invalid event, conflict or exhausted counter | No blob, segment or cache mutation |
| Short/zero-progress staging write or staging sync failure | No partial canonical blob/header and no successful receipt |
| Blob publication or blob-directory sync outcome uncertain | Stop mutations; reconcile and establish durability; a correct orphan is acceptable |
| Header publication or run-directory sync outcome uncertain | Stop mutations; preserve/reconcile a valid empty final segment; never overwrite conflicts |
| Partial frame write | No receipt; explicit recovery may remove only an incomplete final record after verifying retained blobs and authenticated bounds |
| Complete frame, then write/sync error | No receipt; retain the valid event, reconcile and synchronize before an equal retry succeeds |
| Successful synchronization, then lost response | Equal retry returns the exact original event/location without rotation or changed bytes |
| Index replacement failure | Durable event remains authoritative and independently discoverable |
| Reopen after any uncertain mutation | Verify every authoritative object; no fallback through a forged cache or unsupported signed state |

The final implementation must inject failures at each write, file sync, atomic
publication and directory sync, including repeated failures during reconciliation.
Reopen with an independent verifier after each boundary; require zero partial
results on corruption and unchanged complete accepted prefixes. Check exact
byte/record fit and one-over cases, both limits together, overflow, binary/empty/
shared blobs, concurrent append/checkpoint/seal calls and lost-response retries
that would otherwise trigger rotation. Static reader boundary tests do not
exercise these publication obligations.

Recovery must retain every complete valid suffix event, even when unacknowledged
or beyond the latest checkpoint. Complete invalid records and partial headers
remain errors; only an eligible incomplete final record may be truncated and
synchronized. See [crash recovery](crash-recovery.md). Filesystem-specific
durability and physical power-loss behavior require evidence beyond injected
process-level errors. All tests described here are future obligations, not
executed writer/recovery tests or completion of the Phase 1A gate.
