# Project state

Updated: 2026-10-28 (America/New_York).

Current milestone: runtime v1 signed sealing is complete and committed as
`035b23b`. Phase 0B cross-layer design correction is active locally and has not
been pushed. The next implementation gate is a versioned segmented recorder path,
followed by one genuine SBUnix kernel denial; SBUnix work remains blocked on source.

## What exists now

- A documented runtime v1 contract, expanded threat model, revised phase gates,
  five accepted v1 ADRs, and seven proposed cross-layer ADRs.
- Strict version-one event types, canonical bytes, permanent Go/Python vectors,
  domain-separated SHA-256 links, and an append-only file-backed recorder store.
- Content-addressed payloads, full open-run verification, conservative crash-tail
  recovery, idempotent event retries, and a disposable derived index.
- A frozen version-one manifest format with three permanent boundary fixtures.
  Canonical signed bytes cover run ID, event schema, event count, first and terminal
  event hashes, referenced-payload-set digest, completion status, recorder-assigned
  seal time, expected-key fingerprint, and signature algorithm.
- Standard-library Ed25519 signing and verification. Manifest JSON presentation is
  excluded from the signature, so harmless field order or whitespace changes do
  not change the authenticated statement.
- Explicit recorder key generation from cryptographic randomness. The raw key pair
  is synchronized in a temporary private directory and atomically published to
  `keys/`; existing or partial key state is never silently replaced.
- Atomic sealing under the same per-run lock as append. Equal completion-status
  retries verify and return the existing seal; a different status conflicts.
- Sealed-run verification against a caller-supplied expected public key. It checks
  the signature, full event chain, all payloads, event count, first/terminal anchors,
  and referenced-payload set.
- Append and open-run recovery refuse any run containing a manifest. A sealed
  derived index can be rebuilt only after expected-key verification.
- Proposed v2 contracts preserve v1 while adding source sequence,
  process/agent identity, request correlation, predecessor-in-canonical hashing,
  binary segments, record checksums, signed checkpoints, capability/proxy boundaries,
  side-effect-safe replay, and a source-gated kernel-host transport decision.
- The first Phase 1A slice now implements the isolated event v2 structure,
  validation, canonical encoder, domain-separated hash, field-sensitivity tests,
  and three permanent Go/Python vectors. It is not yet accepted for SBUnix because
  the required independent C checker and target toolchain are unavailable.
- The second Phase 1A slice implements strict canonical decoding plus the proposed
  segment v2 header and record codec. It checks CRC32C, event hashes, run identity,
  recorder/source sequences, duplicate event IDs, predecessor links, size limits,
  and truncated versus corrupt data. This is an in-memory format layer, not yet a
  durable rotating segment store.

## Important invariants established

1. An event acknowledgement follows synchronized log storage; a seal acknowledgement
   follows durable atomic manifest publication and run-directory synchronization.
2. A failed append or seal may have committed. An identical retry discovers and
   returns the durable result instead of creating a duplicate or new signature.
3. The event log and referenced blobs are authoritative while a run is open. The
   signed manifest joins them as authoritative state after sealing; the index remains
   disposable.
4. A signature is checked against an expected public key supplied outside the run
   directory. An attacker cannot establish trust by replacing history and choosing
   a new key beside it.
5. The signed count and terminal hash detect deletion of a valid final event suffix,
   which an open hash chain alone cannot detect.
6. Any existing invalid manifest fails closed. It is never overwritten or treated
   as permission to append or recover.
7. Empty runs have zero first and terminal hashes. Repeated payload references are
   deduplicated in a sorted, domain-separated payload-set digest.
8. The implementation serializes one process's writers. It does not claim
   cross-process exclusion or distributed exactly-once behavior.

## Checks executed after the final changes

Environment: Go 1.26.2 darwin/arm64, Python 3.14.5. The sandbox cannot use the
default Go build cache, so Go commands used
`GOCACHE=/tmp/aegis-go-build-cache`.

| Command | Result |
|---|---|
| `gofmt -w internal/manifest internal/store internal/verify` | Completed |
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed |
| `go test ./...` through `make check` | All eight implemented packages passed |
| `go test -race ./...` through `make check` | All eight implemented packages passed |
| `go vet ./...` through `make check` | Passed with no diagnostics |
| `python3 -m unittest discover -s scripts -p 'test_*.py' -v` | 4 tests passed; 4 v1 event, 3 v2 event, and 3 manifest fixtures checked |
| `go test -coverpkg=./internal/manifest,./internal/store,./internal/verify ...` | Passed; combined statement coverage 79.7% |
| `go test -coverprofile=... ./internal/eventv2 ./internal/segment` | Passed; combined v2 foundation statement coverage 82.9% |
| `git diff --check` | Passed |

Tests directly cover:

- strict manifest JSON, canonical-field sensitivity, stable enums, signatures,
  wrong keys, key fingerprints, blob-set ordering/deduplication, and boundary vectors;
- durable key generation, file modes, repeat generation, partial key state, broad
  private-key permissions, and public/private mismatch handling;
- empty and populated seals, equal retries, conflicting status, atomic publication,
  ambiguous publication outcome, and a response lost after durable sealing;
- event alteration, terminal-suffix deletion, payload alteration, manifest-field
  alteration, signature alteration, wrong expected key, and harmless JSON reformat;
- append/recovery rejection after sealing, invalid-manifest preservation, missing
  manifests, unsafe run IDs, and authenticated sealed-index rebuilds;
- all earlier event, append, verification, recovery, concurrency, and index tests.

## Honest limitations

There is no HTTP service, CLI, Python SDK, deterministic invoice demonstration,
replay engine, policy enforcement, kernel integration, or UI. The recorder core
and sealing functions are Go library APIs and have not been benchmarked.

Sealing proves that the verified files match a statement signed by the holder of
the expected recorder key. It cannot prove that the recorder was honest, captured
every action, used a truthful timestamp, or observed effects outside its boundary.
Key theft permits alternate signed histories. Deleting an entire run or its
manifest requires a separately trusted inventory or external anchor to detect.

The store rescans the full log and every referenced blob before each append. There
is no cross-process writer lock, key rotation/revocation, encrypted or hardware-backed
private key, orphan-blob collection, external anchoring, or physical power-loss
validation across filesystems. Raw payloads and raw private-key files are not
encrypted. Public-key distribution remains a deployment responsibility.

Open decisions: final GitHub namespace and license review before publication;
public-key distribution, rotation and revocation; external run inventory/anchoring;
actual SBUnix repository/revision and audit bridge; exact v2 bytes and segment
limits; disposable SQLite driver; filesystem durability characterization.

## Reproduction

From the repository root:

```sh
export GOCACHE=/tmp/aegis-go-build-cache
make check
```

This command does not start a service, create production credentials, contact a
model, or perform a financial operation. Tests create only temporary test keys.

## Current local checkpoint

The approved Phase 0B documentation correction should be committed locally as:

```text
docs: define Aegis cross-layer v2 architecture gates
```

It preserves implemented v1 contracts, adds proposed ADRs 0006–0012, and records
the SBUnix blocker. It contains no kernel or v2 implementation claim. Do not push
this checkpoint as a finished kernel milestone.

## Exact next-session prompt

Continue Aegis Phase 0B/1A. Preserve all v1 bytes and vectors. If the SBUnix source
has been supplied, inspect it completely and replace proposed transport/capability
assumptions with cited source facts before kernel code. Otherwise freeze exact event
v2 bytes and segment v2 header/record/checksum/rotation/checkpoint contracts, add
independent fixtures, and implement only the minimal recorder path required for the
future denial event. Do not start HTTP, replay, proxy, policy, UI, transparency,
kernel mocks, publication, or pushing around the missing source. Run all existing
checks plus new vector, corruption, truncation, and recovery tests, then update this
ledger with exact evidence.
