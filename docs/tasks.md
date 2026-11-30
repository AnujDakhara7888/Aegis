# Granular acceptance checklist

## Current assignment
- [x] Inspect workspace, instructions, Git state, Go/Python versions.
- [x] Present tree, assumptions, format and checklist before edits.
- [x] Define repository layout, module, license, ignore rules and Make targets.
- [x] Write architecture, event/canonical/storage/recovery/signature contracts.
- [x] Write threat model, limitations, kernel spike, roadmap and ADRs.
- [x] Implement stable typed enums, event/input types and bounded validation.
- [x] Reject ambiguous JSON and recorder-owned fields in client input.
- [x] Implement canonical encoder with explicit absence and sorted attributes.
- [x] Freeze independent Go/Python-checked golden vectors.
- [x] Implement domain-separated SHA-256 chain calculation.
- [x] Test boundaries, all field sensitivity, enum coverage and invalid inputs.
- [x] Run gofmt, unit tests, race detector, vet and Python unittest checks.
- [x] Record actual results, limitations, commit sequence and next task.

## Remaining recorder acceptance tests (future)

### Milestone 1 storage slice — complete

- [x] Implement strict read-only verification for open logs and referenced blobs.
- [x] Classify incomplete, complete-without-newline, and corrupt final records.
- [x] Implement explicit recovery without discarding complete invalid records.
- [x] Publish content-addressed payloads with file and directory synchronization.
- [x] Serialize per-run appends and assign authoritative recorder fields.
- [x] Return identical event-ID retries and reject conflicting retries.
- [x] Build and atomically replace a fully derived index.
- [x] Reopen runs and rebuild a deleted or invalid index from authoritative state.
- [x] Test concurrent ordering, parent rules, mutation, deletion, and reordering.
- [x] Test missing/replaced blobs, partial writes, sync failure, and lost response.
- [x] Run formatting, all tests, race detection, vet, and Python vector checks.
- [x] Update storage/recovery docs and project-state with executed evidence.

### Milestone 2A signed sealing — complete

- [x] Freeze canonical manifest and blob-set bytes with Go/Python vectors.
- [x] Implement strict manifest types, validation, JSON, signing, and verification.
- [x] Generate and durably store a private recorder key pair with restrictive modes.
- [x] Seal empty and populated runs atomically under the per-run append lock.
- [x] Make equal seal retries idempotent and conflicting retries fail closed.
- [x] Verify sealed content against a caller-supplied expected public key.
- [x] Detect event, terminal-suffix, blob, manifest, signature, and wrong-key changes.
- [x] Reject append and recovery after a manifest is published.
- [x] Inject ambiguous manifest publication and lost-response failures.
- [x] Run formatting, tests, race detection, vet, and both vector checkers.
- [x] Update architecture, threat model, limitations, and project state.

### Remaining Milestone 2 work

- [ ] Authenticate non-health routes; enforce body/header/time limits.
- [ ] End-to-end deterministic invoice trace with causal edges, mock labels.

### Phase 0B design correction / Phase 1A recorder — active

- [x] Inspect the runtime repository; record the later supplied SBUnix source intake.
- [x] Preserve event/storage/manifest v1 rather than silently rewriting frozen bytes.
- [x] Propose event schema v2 and segmented storage v2 as separate versions.
- [x] Define replay/side-effect, capability/budget, and transport decision contracts.
- [x] Add proposed ADRs for event v2, segments, transport, capabilities, replay,
  trusted proxy, and optional transparency.
- [x] Expand the threat model and limitations without claiming kernel support.
- [x] Obtain the exact SBUnix repository, branch/commit, and build instructions;
  separately identify ignored userspace sources and an untracked build override.
- [x] Inspect user processes, syscalls, process structure, scheduler, allocator,
  filesystem, devices, QEMU configuration, host communication, and tests.
- [x] Pin the supplied revision and 323 per-file identities in a reviewed manifest;
  add read-only drift checks and adversarial inventory tests. This does not archive
  ignored bytes or establish a complete reproducible build-input closure.
- [x] Preserve/version all tracked sources plus ignored userspace/build inputs
  in a source-only bundle, separating local inputs from the supplied revision;
  verify per-file bytes, tracked Git blobs/tree and offline rejection cases.
- [x] Add a bounded snapshot-only observer for the pinned prebuilt baseline,
  with raw output/hash evidence and fail-closed summary/lifecycle tests; this
  establishes neither clean-build reproduction nor a passing kernel gate.
- [ ] Establish a working target linker and clean source rebuild; investigate
  the observed `oom_test` failure before accepting a kernel baseline.
- [ ] Complete event v2 acceptance with an independent C checker on the verified
  SBUnix toolchain.
- [x] Prepare an independent freestanding C canonical-v2 parser/hash checker;
  exercise permanent bytes and malformed/boundary inputs on the host with
  sanitizers, and compile against preserved RV64 headers. This is not target
  execution/acceptance, an encoder or a segment checker; keep the writer gate closed.
- [x] Freeze proposed event v2 bytes in Go/Python with three permanent vectors;
  keep ADR 0006 proposed until the independent C checker runs with SBUnix tooling.
- [ ] Complete segment v2 acceptance with permanent fixtures, rotation, recovery,
  checkpoint details, and independent format verification.
- [x] Prepare independent C header/record frame decoders with CRC32C, canonical
  validation, stored-hash checks, exact consumption and zero failure outputs;
  check permanent frames, every truncation/bit mutation and repaired-CRC attacks
  on host with sanitizers, plus RV64 compile-only validation. Target segment/run
  verification and target execution remain required; the writer gate stays closed.
- [x] Prepare independent C whole-segment verification with header-bound run,
  recorder/hash continuity, local ID/source checks, exact 16 MiB/10,000-record
  limits and caller-bounded scratch; test permanent bytes/cuts, rehashed history,
  counter/capacity exhaustion and partial tails with host sanitizers. Compile
  against preserved RV64 headers; the separate complete-run API below supplies
  cross-segment host checks. Target execution remains incomplete; writer gate closed.
- [x] Prepare independent C complete-run verification with expected run/header
  binding, global IDs/backward parents/source lifetimes, exact segment limits and
  caller-bounded total-run scratch. Check permanent runs/cuts, all four-event
  partitions, rehashed cross-segment attacks, capacity reuse and limit continuation
  on the host with sanitizers, plus RV64 compile-only probes. Target execution,
  blobs/signatures and recorder durability remain open; writer gate stays closed.
- [x] Implement and test the proposed segment header, bounded record, CRC32C,
  strict event decode, event hash, run/sequence/source/chain, and truncation checks.
- [x] Add three permanent segment fixtures independently constructed in Python;
  require Go encode/decode and Python byte/hash/CRC checks without regeneration.
- [x] Verify ordered complete-run images across segments: expected run binding,
  header number/sequence/hash, global IDs, backward parents, interleaved source
  continuity, empty-segment rules and truncated/corrupt classification.
- [x] Test every byte truncation boundary, individually valid disconnected
  segments, cross-segment semantic failures, and side-effect-free verification.
- [x] Add read-only filesystem discovery of canonical numbered segments with
  filename/header continuity and mixed-layout/unsupported-signed-state rejection.
- [x] Verify all referenced v2 blobs by exact size and SHA-256, including shared
  and empty blobs; reject conflicting sizes, symlinks and nonregular files.
- [x] Test permanent run fixtures on disk, malformed layouts, missing/replaced
  blobs, static symlink/FIFO substitutions, unchanged filesystem state and the
  unauthenticated valid-prefix limitation.
- [x] Derive a deterministic in-memory v2 index only after full filesystem/blob
  verification, with segment-local framed-record locations checked against
  permanent independent fixtures; never read or publish the disposable cache.
- [x] Test cache independence, empty runs/final segments, caller mutation,
  corrupt/truncated/signed-state failures without partial indexes, changed blobs
  despite valid caches, and the cached-terminal-hash suffix-deletion limitation.
- [ ] Add durable numbered file rotation and safe v2 content-addressed blobs.
- [x] Specify proposed append retry identity, exact rotation preflight, blob/header
  publication order and uncertain-I/O obligations; leave API/host primitives and
  writer/recovery fault tests unfinished, without waiving independent C acceptance.
- [x] Inspect incomplete final record byte images without mutation, verify the
  retained run prefix, and report segment-local boundaries; refuse partial
  headers, complete corruption, nonterminal truncation and exceeded limits.
- [x] Check every byte cut against permanent independent complete-run fixture
  offsets, cross-segment semantic faults and the exact 10,000-record boundary.
- [x] Inspect a quiescent open v2 filesystem tail without repair, verifying every
  retained complete record and referenced blob before reporting a boundary.
- [x] Check permanent fixture byte cuts on disk, blob-reference completion,
  retained corruption, signed-state refusal and unchanged filesystem snapshots.
- [x] Add permanent-fixture-seeded native fuzz targets for canonical, header and
  record decoding plus complete-run/tail agreement, exact retained bytes,
  classified zero-result failures and unchanged inputs; expose a bounded command.
- [x] Execute bounded v2 mutation fuzzing and full seed/race/vector checks;
  retain the independent C/toolchain writer prerequisite and unfinished gate.
- [x] Verify exact 16 MiB/10,000-record reader limits through filesystem verification,
  index derivation and tail inspection; check linked continuation, local offsets,
  incomplete last CRC, and complete/incomplete over-limit rejection without writes.
- [x] Check filesystem logical history across every linked-fixture partition with
  fresh hashes/checksums, forged caches and partial suffixes; correct strict run
  verification so complete retained corruption takes precedence over truncation.
- [x] Check multiple distinct/shared binary blobs through one-, four- and eight-
  segment readers at 32 KiB boundaries and the 1 MiB payload limit; reject each
  damaged retained blob even beside a partial final record, without file changes.
- [ ] Add synchronized v2 append/recovery and partial-write/sync/response-loss tests.
- [x] Specify proposed checkpoint publication order, logical prefix boundaries,
  immutable retry identity, failure obligations and trusted-receipt rollback bounds;
  leave exact canonical bytes, independent fixtures and implementation unaccepted.
- [ ] Add synchronized signed checkpoints and rebuildable v2 index.
- [ ] Run the complete Phase 1A milestone gate and push only on 2026-11-05 if complete.
- [ ] Decide the disposable SQLite driver and dependency policy.
- [ ] Reorder or disable obsolete scheduled work that bypasses the kernel gate.

### Phase 1B thin-kernel go/no-go

- [ ] Bind one real SBUnix user process to an Aegis run.
- [ ] Install one process-bound capability and deny one unauthorized operation.
- [ ] Emit a structured denial through a bounded kernel ring and verified channel.
- [ ] Ingest, canonicalize, segment, verify, and display the denial in Go.
- [ ] Automate the complete QEMU path and framing/correlation failure cases.

## Automation checkpoint evidence — 2026-10-29 (original schedule)

Phase 1A is active; Phase 1B and later phases have not begun. The starting tree was
clean on `main` at `778d27a`, three commits ahead of cached `origin/main`. No push
is authorized before the November 8 completion gate. The existing docs, event and
segment commits are retained. No SBUnix source or target toolchain is present.
Focused Go segment and independent Python segment-vector tests passed before the
full checkpoint checks; exact final results are recorded in
[project state](project-state.md). Remaining Phase 1A work above is not complete.

## Automation checkpoint evidence — 2026-10-30 (before schedule revision)

Phase 1A remains active and incomplete. Started with a clean `main` at `3f0f52f`,
four commits ahead of cached `origin/main`. Added one read-only filesystem and
referenced-blob verification section; no writer or kernel work. The existing
Go/C/Python acceptance prerequisite remains in force because SBUnix source and
tooling are absent. Checks and coverage are recorded in [project state](project-state.md).
No push is authorized on October 30; the next possible gate is November 8.

## Schedule revision — 2026-10-30

- [x] Update the existing Aegis automation in place to target December 31, 2026,
  with every phase window and push gate in 2026; preserve daily 09:00
  America/New_York runs and stop recurrence after December 31.
- [x] Reconcile active dates in the roadmap, project state and this checklist;
  label original checkpoint dates as historical rather than rewriting evidence.
- [x] Verify persisted prompt/schedule and unchanged model, reasoning effort,
  project, execution environment and active status; only one automation exists.
- [x] Preserve complete-and-pushed prerequisites and all acceptance checks. A
  missed gate requires reporting/replanning; no alternate-date push or skipped phase.
- [x] Supply actual SBUnix source/revision (owner attachment November 13).
- [ ] Verify target build/link support and independent C fixture acceptance to
  unblock the writer; the shorter schedule does not waive this prerequisite.

The current phase table is in [roadmap](roadmap.md). November 5 supersedes the
original November 8 Phase 1A gate quoted in the historical evidence above.

## Automation checkpoint evidence — 2026-11-01

Phase 1A remains active and incomplete. Started with a clean `main` at `4f2b437`,
six commits ahead of cached `origin/main`; remote state was not refreshed. Added
read-only in-memory index derivation from fully verified open v2 segments/blobs.
Durable index publication and expected-key signed-state rebuilding remain open;
the combined checkpoint/index acceptance item above is deliberately unchecked.
Exact checks are recorded in [project state](project-state.md). Actual supplied
SBUnix source/revision and target tooling remain absent, blocking independent C
acceptance and the v2 segment writer. No later phase began and no push was made.
The next possible push remains November 5, only after the complete milestone gate.

## Automation checkpoint evidence — 2026-11-02

Phase 1A remains active and incomplete. Started clean on `main` at `a9cb4a9`,
seven ahead of cached `origin/main`; no remote refresh. Added read-only open-run
byte-image tail inspection with independently pinned byte-cut boundaries and
retained-prefix verification. The synchronized append/recovery item stays unchecked:
filesystem repair, blobs/checkpoint bounds and I/O fault tests are not implemented
by this API. Exact checks and coverage are in [project state](project-state.md).
Actual supplied SBUnix source/revision and target tooling remain absent, blocking
independent C acceptance and the v2 writer. No later phase began and no push was
made. Push only November 5 if the entire Phase 1A gate passes.

## Automation checkpoint evidence — 2026-11-03

Phase 1A remains active and incomplete. Started clean on `main` at `09cb3cf`, eight
ahead of cached `origin/main`; no remote refresh. Added read-only filesystem tail
inspection with complete retained-record/blob verification and independently pinned
byte-cut boundaries. Strict `Verify`/`BuildIndex` still reject truncated records.
Synchronized append/recovery acceptance remains unchecked: inspection never writes,
synchronizes or authorizes repair. Checks and coverage are in
[project state](project-state.md). Actual supplied SBUnix source/revision and target
tooling remain absent, blocking independent C acceptance and the v2 writer. No
later phase began; no push was made. Push only November 5 if the complete Phase 1A
gate passes. Missing prerequisites do not permit a later-phase start or alternate
push date; a missed gate requires revised dates.

## Automation checkpoint evidence — 2026-11-04

Phase 1A remains active and incomplete. Started clean on `main` at `2e7944e`, nine
ahead of cached `origin/main`; no remote refresh. Added four permanent-fixture-seeded
native fuzz targets and a configurable bounded `make fuzz-v2` command. They check
strict decode/re-encoding, bounded frame consumption, unchanged inputs, zero results
on failure and exact agreement of run verification with retained-tail inspection.
Record mutation also refreshes CRC32C on a separate candidate to exercise deeper
parsing. Exact checks, coverage and mutation counts are in
[project state](project-state.md). Runtime code and permanent fixtures are unchanged.
Actual SBUnix source/revision and target tooling remain absent, blocking independent
C acceptance and the v2 writer. Durable rotation, blob publication, synchronized
append/recovery and I/O fault tests, signed checkpoints, durable index publication
and the full gate remain open. No later phase began; no push was made. November 5
remains the sole possible Phase 1A push date if the entire milestone passes; a
missed gate requires revised dates, with no alternate push or later-phase catch-up.

## Phase 1A gate assessment — 2026-11-05

**Blocked and incomplete; no push. Revised gate dates are needed.** Started clean
on `main` at `01e0ba4`; successful remote fetch confirmed ten ahead, zero behind
before this checkpoint. Actual supplied SBUnix source/revision and target tooling
are still absent, blocking independent C acceptance and the v2 writer. Durable
segments/rotation, safe blob publication, synchronized append/recovery with I/O
fault tests, signed checkpoints and durable index publication remain unchecked.
No Phase 1B or later work may begin until Phase 1A is genuinely complete and pushed.

Added exact segment-limit reader integration tests using generated valid stress
images; permanent independent fixtures and all production/v1 code are unchanged.
All nine Go packages passed uncached tests and race detection; formatting, vet,
six Python/vector tests and all four bounded fuzz targets passed. Changed-package
coverage is 91.8%. Limited worktree/reachable-history secret-pattern scans, local
documentation links and diff checks passed. Exact evidence and scan limitations
are in [project state](project-state.md). Missing C/QEMU source/support and missing
v2 durability implementations prevent completion of the full milestone gate.

## Missed-gate follow-through — 2026-11-06

Phase 1A remains the earliest incomplete phase; November 5 was missed. Started
clean on `main` at `215fc15`, eleven ahead and zero behind cached `origin/main`;
no remote refresh. No actual supplied SBUnix source/revision or target build/test
support was found. Independent C acceptance still blocks the v2 writer. Revised
gate dates are needed; Phase 1B cannot start and no alternate-date push is allowed.

Completed one documentation section: the proposed
[checkpoint publication/recovery contract](v2-checkpoint-contract.md), correcting
ADR 0007's publication-before-signing contradiction and defining prefix boundaries,
immutable retries, uncertain failures, recovery bounds and rollback limits.
Canonical signing bytes, fixtures and all checkpoint implementations/fault tests
remain open. No runtime, tests or permanent fixture changed; no new test is claimed
for this unimplemented design. The full existing Go/race/vet/format and six Python
checks passed, along with 13 unique local documentation targets, a limited
106-file known-secret-pattern audit and unchanged-code/diff checks. Exact evidence
is in [project state](project-state.md). Keep the checkpoint local; no later phase,
push, release, tag or deployment.

## Missed-gate reader correction — 2026-11-07

Stayed within incomplete, unpushed Phase 1A; November 7 is in the Phase 1B calendar
window but its prerequisite is absent. Started clean at `9f97680`, twelve ahead and
zero behind cached origin/main; no remote refresh. Actual supplied SBUnix source,
revision and tooling remain absent. Revised gate dates are needed; no alternate
push or later-phase start is authorized.

Added 88 filesystem history cases across all four partitions of the three linked
fixture events, plus three direct byte-image regressions. Nineteen initial failures
exposed complete global-history corruption being classified as final truncation.
Strict run verification now checks the retained prefix before that classification.
All Go/race/vet/format checks and six Python/vector tests passed; changed-package
coverage is 93.7% (segment) and 91.8% (verifyv2). A bounded run/tail fuzz pass reported
331,091 executions without a failing corpus. Exact evidence and limitations are in
[project state](project-state.md). V1 code and permanent fixtures are unchanged.
Writer, recovery, checkpoints and durable index acceptance remain unchecked. Keep
this checkpoint local; no later phase, push, tag, release or deployment.

## Missed-gate multi-blob acceptance — 2026-11-08

Stayed within incomplete, unpushed Phase 1A. Started clean at `73ad7dd`, thirteen
ahead and zero behind cached origin/main; no remote refresh. Actual supplied
SBUnix source/revision and target tooling remain absent, blocking independent C
acceptance before the writer. November 5 was missed; revised gate dates are needed.
No alternate-date push or Phase 1B start is authorized.

Added multi-blob reader acceptance across one, four and eight segments: eight
events, six distinct blobs, absent/empty/shared references, binary payloads around
32 KiB and at the 1 MiB maximum, forged caches, ignored orphans and partial tails.
All 66 damaged-blob cases fail with zero results and unchanged files, including
retained-blob failures beside partial final records. No defect was found. Generated
stress inputs supplement permanent independent fixtures; production/v1 code and
all fixtures are unchanged. All Go/race/vet/format checks and six Python/vector
tests passed; changed-package coverage remains 91.8%. Exact evidence and limits
are in [project state](project-state.md). Writer/recovery/checkpoint/durable-index
acceptance remains unchecked. Keep the checkpoint local; no push, tag, release,
deployment or later phase.

## Missed-gate append and rotation contract — 2026-11-09

Stayed within incomplete, unpushed Phase 1A. Started clean at `f572e25`, fourteen
ahead and zero behind cached origin/main; no remote refresh. Actual supplied
SBUnix source/revision and target tooling remain absent, blocking independent C
acceptance before the writer. November 5 was missed; revised gate dates are needed.
No alternate-date push or Phase 1B start is authorized.

Specified the proposed [append, blob and rotation contract](v2-append-contract.md):
retry identity before new recorder metadata/rotation, checked preflight at existing
limits, counter exhaustion, complete-header and verified blob publication,
synchronization, uncertain-I/O reconciliation and future fault-test obligations.
Writer API/staging/host primitives and all implementations/fault tests remain open;
no new test is claimed for this design. Runtime, tests, fixtures and dependencies
are unchanged. All 9 Go packages and race checks executed and passed; formatting,
vet, 6 Python/vector tests, 14 local documentation targets, a limited 109-file
known-secret-pattern audit and diff checks passed. No changed package exists for
coverage. Exact evidence is in [project state](project-state.md). Writer/recovery/
checkpoint/durable-index acceptance stays unchecked. Keep the checkpoint local;
no push, tag, release, deployment or later phase.

## Phase 1B gate assessment — 2026-11-13

This assessment preceded the owner's source attachment; see the intake below for
the changed source-availability status. The incomplete-phase/push decision holds.

**Blocked at prerequisites; no push. Revised gate dates are needed.** Phase 1A
remains incomplete and unpushed after November 5; Phase 1B cannot begin or pass
today's gate. Started clean at `ba2d8d4`, fifteen ahead and zero behind cached
origin/main, with no remote refresh. Actual supplied SBUnix source/revision and
target build/test support remain absent, blocking independent C acceptance before
the v2 writer. Durable writing/rotation, blob publication, synchronized recovery
and I/O fault tests, signed checkpoints and durable signed-state index publication
remain unchecked. No later-phase start or alternate-date push is authorized.

Recorded the gate assessment only; no runtime, test, dependency, frozen-format or
permanent-fixture change. Existing `make check` passed formatting, all nine Go
packages, race detection, vet and six Python/vector tests; normal and race Go
results were cached. No changed Go package exists for coverage. Missing genuine
C/kernel/QEMU support and unimplemented v2 durability checks prevent a complete
milestone gate. Fourteen local Markdown targets, a limited known-secret-pattern
scan of 109 worktree files and 227 reachable historical blobs, runtime/fixture
preservation and diff whitespace checks passed. Exact scope and scan limitations
are in [project state](project-state.md). Keep this documentation checkpoint local;
no push, tag, release or deployment.

## Supplied SBUnix source intake — 2026-11-13

Inspected `/Users/anujdakhara/Downloads/os` at `8aed0eb` without modifying it.
The [audit](sbunix-source-audit.md) cites actual source/ABI/lifecycle/device/test
paths and inventories ignored userspace sources/build overrides outside that
commit. Added an RV64 compile-only ABI probe and compiled the supplied syscall
implementation with Homebrew Clang; target linking and a full rebuild remain
unestablished. This is not an independent event/segment C checker.

An isolated snapshot boot of the supplied prebuilt image reported 261/261 kernel
assertions and 98/99 userspace programs passing; `oom_test` failed two assertions.
No source-to-binary or passing kernel-baseline claim. Supplied artifact hashes
were unchanged. Shared console output cannot authenticate kernel-origin frames.
ADRs remain proposed. Phase 1A writer/recovery/checkpoint/index items stay open;
no Phase 1B implementation or push. Revised milestone gate dates remain needed.

Section checks passed: RV64 ABI probe/object-header verification, rejection of
native host compilation, actual syscall RV64 compilation with `-Wall -Werror`,
and `make check` (format, nine Go packages/race checks, vet, six Python/vector
tests; Go test results cached). No changed Go package for coverage. Existing
runtime, permanent fixtures, dependency/build configuration and vector tests are
unchanged. This section does not accept the writer format or complete a milestone.
Sixteen local Markdown targets, 29 initial source citation ranges, a limited
111-file worktree known-secret-pattern scan and diff whitespace checks also passed;
scan scope and remaining blockers are recorded in [project state](project-state.md).

## Preserved supplied-source bytes — 2026-11-15

Preserved all 323 supplied source files in a versioned
[source-only bundle](../third_party/sbunix-source/README.md), including the 120
ignored userspace files and local build override outside the supplied Git revision.
The manifest separates tracked/local origins; offline verification checks bounded
archive membership, content SHA-256, Git blobs and reconstructed tracked tree.
Seven new adversarial bundle tests pass. All archived bytes match the supplied
source; no supplied file, runtime, dependency or permanent fixture was changed.

`make check` passed formatting, nine Go packages/race checks, vet and 20 Python
tests (existing vectors, seven bundle and seven checkout tests; Go results cached).
The preserved headers and syscall implementation compiled in an isolated copy to verified RV64
objects. This is neither a target link nor C vector execution, clean rebuild or
passing kernel baseline. Exact evidence, link/secret checks and limitations are in
[project state](project-state.md). Remain in incomplete, unpushed Phase 1A; target
toolchain/C acceptance and v2 durability implementations remain open. Revised gate
dates are needed. No later phase, push, release, tag or deployment.


## Repeatable prebuilt baseline observation — 2026-11-16

Stayed within incomplete, unpushed Phase 1A. Started clean at `64e874d`, nineteen
commits ahead of cached origin/main; no remote refresh. The Phase 2 calendar window
does not waive earlier completion/push prerequisites. Revised gate dates are needed.

Added a pinned-artifact, bounded QEMU observer and nine parser/process/CLI tests.
It uses snapshot disk writes, no guest input/NIC/monitor, records raw console and
hashes, rejects failed/incomplete evidence and never labels an observation as
source-to-binary or milestone acceptance. The real baseline again reports 261/261
kernel assertions but 98/99 userspace programs, with two `oom_test` assertions
failing. A second observation hit its 45-second bound during `usertests` and
correctly reports incomplete evidence. Artifacts and all supplied source identities
remain unchanged. The
[audit](sbunix-source-audit.md) documents the test's bounded allocation loops and
fixed kernel memory boundary without claiming a root cause or changing tests.

Exact checks and retained evidence are in [project state](project-state.md).
Target linking/clean rebuilding, baseline investigation, independent target C
fixtures and all remaining v2 durability work stay unchecked. No Phase 1B work,
push, tag, release or deployment.

## Phase 2 prerequisite assessment and C preparation — 2026-11-24

The November 24 gate cannot pass: Phase 1A remains incomplete and unpushed, so
Phase 1B and Phase 2 cannot start. Revised gate dates are required after the missed
November 5/13 gates. Started clean at `2b54ee4`, twenty ahead of cached origin/main;
no remote refresh or current divergence claim. Preserved prior work and fixtures.

Completed one Phase 1A preparatory section: an independent C canonical-v2
parser/SHA-256 checker, host batch adapter and nine host tests. The tests use
permanent event bytes and canonical bodies from permanent segment fixtures;
malformed fields, every fixture truncation, Unicode, exact limits and hash-padding
boundaries fail or pass as specified. All 38 Python tests plus Go formatting,
nine Go packages, race detection and vet passed through `make check`. All nine C
tests also pass under address/undefined-behavior sanitizers; C coverage is 100%
lines/functions, 99.55% regions and 97.65% branches. No changed Go package exists.

The actual 323-file supplied identity and offline source bundle still verify.
The checker compiles against preserved SBUnix libc headers to an RV64 relocatable
with unresolved compiler-generated `memcpy`. No target linker/execution, clean
build or new QEMU run is claimed. Target C event/segment acceptance, the failing/
incomplete prebuilt baseline investigation and remaining v2 durability work stay
unchecked. Exact evidence and limitations are in [project state](project-state.md).
Keep this checkpoint local; no later phase, push, tag, release or deployment.

## Phase 3 prerequisite assessment and C framing — 2026-11-25 through 2026-11-26

The Phase 3 calendar window cannot start: Phase 1A remains incomplete and unpushed,
and the November 5/13/24 gates did not pass. Revised gate dates are required.
Started clean at `fa03453`, twenty-one ahead of cached origin/main; no remote
refresh or fresh divergence claim. Preserved earlier work and all frozen fixtures.
Work began November 25 and finalized November 26 using Git's native commit date.

Completed one Phase 1A preparatory section: independent C header/record frame
decoders, a host adapter and ten host tests. Permanent bytes, exact consumption,
every truncation/bit mutation, repaired checksums and boundary cases pass. All 48
Python tests plus Go formatting, nine Go packages, race detection and vet pass
through `make check` (Go tests cached). Ten new tests also pass under host address/
undefined-behavior sanitizers; framing-core LLVM lines/functions/regions/branches
are all 100%. No changed Go package exists for coverage.

The supplied 323-file identity and offline bundle still verify. Both C cores
compile against preserved SBUnix headers to RV64 relocatables; target linking/
execution, clean rebuild, complete C segment/run verification and investigation
of the failing/incomplete prebuilt baseline remain open. This is frame preparation,
not segment/run or milestone acceptance. Exact evidence is in
[project state](project-state.md). Writer/rotation/blobs/recovery/I/O faults/signed
checkpoints/durable index remain incomplete. No later phase, push, tag, release or
deployment; keep this checkpoint local.

## Phase 1A whole-segment C preparation — 2026-11-26

Stayed in incomplete, unpushed Phase 1A despite the Phase 3 calendar window.
Started clean at `421a475`, twenty-two ahead of cached origin/main; no remote
refresh or current remote-divergence claim. November 5/13/24 gates could not pass;
revised gate dates are required, with no alternate-date push or later-phase start.

Added C whole-segment verification, borrowed validated event link fields, a host
adapter and eleven tests. Permanent segments/every cut, rehashed history attacks,
source lifetimes, counter/scratch exhaustion, partial tails and exact 16 MiB/
10,000-record boundaries pass. `make check` passed all nine Go packages/race, vet,
formatting and 59 Python tests (Go results cached). All 30 C-focused tests passed
host address/undefined-behavior sanitizers. Segment-core LLVM host coverage is
100% lines/functions/regions/branches; event-core lines/functions 100%, regions
99.57%, branches 97.70%. No changed Go package exists for coverage.

Both C cores compile to RV64 relocatables against preserved SBUnix headers;
supplied identities/offline bundle still verify. Linking, target event/segment
execution, complete-run C checks, clean rebuild and failing/incomplete baseline
investigation remain open. Writer/rotation/blobs/recovery/I/O faults/checkpoints/
durable index remain incomplete; writer gate is closed. Exact evidence and scope
are in [project state](project-state.md). Keep this checkpoint local; no later
phase, push, tag, release or deployment.


## Repeatable RV64 compile preparation — 2026-11-29

- [x] Automate verified-source ABI/event/segment compile-only probes, preserving
  tool/input/object identities, diagnostics and failed evidence in a fresh private
  directory; reject output collisions and incorrect RV64 ELF headers.
- [x] Test corruption-before-execution, command/snapshot/scope contracts, tool
  mutation, missing tools/objects, compiler failure/timeouts and wrong ABI headers.
- [x] Run actual Clang 22.1.7 probes against preserved supplied headers; all three
  relocatables pass. See [scope and reproduction](sbunix-compile-probes.md) and
  [project evidence](project-state.md). Preserve concurrent C edits separately.
- [ ] Resolve target linking, clean source rebuild, failing baseline and target C
  fixture acceptance before the Phase 1A writer prerequisite can open.

Phase 1A remains incomplete/unpushed despite the Phase 3 calendar window. Revised
gate dates are needed; no alternate-date push or later-phase work is authorized.


## Independent C complete-run preparation — 2026-11-29

Phase 1A remains incomplete/unpushed despite the Phase 3 calendar window; revised
gate dates are required. Started clean at `7160e79` and preserved the separate
concurrent `1357d90` compile-runner checkpoint. Added C complete-run context,
host adapter and eleven host tests; exact checks/coverage are in
[project state](project-state.md). All nine Go packages/race, vet, formatting and
77 Python tests pass; 41 C tests also pass host sanitizers. Final inputs pass
RV64 compile probes, with no target linking/execution, clean build or QEMU rerun
claimed. The earlier failing/incomplete baseline remains unresolved. Writer,
rotation/blobs, synchronized recovery/I/O faults, signed checkpoints and durable
index remain unfinished. Keep this section local; no later phase or push.

## Independent C retained-tail preparation — 2026-11-30

- [x] Inspect complete runs or a verified retained prefix before an incomplete
  final record in C, reporting exact local boundaries without writes or repair.
- [x] Reject partial headers, nonterminal truncation, complete retained corruption,
  scratch exhaustion and over-limit segments with zero report fields.
- [x] Check every permanent complete-run byte cut, partitions, semantic attacks,
  exact limits, capacity reuse and unavailable-blob/deleted-suffix controls.
- [x] Pass `make check` (nine Go packages/race, vet, formatting, 88 Python tests),
  52 C sanitizer tests and verified-source RV64 compile probes. Inspector/shared
  run-helper line coverage is 100%; exact subset scope is in
  [project state](project-state.md).
- [ ] Resolve target linking/clean rebuilding, failing baseline and independent
  target C fixture acceptance; implement remaining Phase 1A durability work.

Remain in incomplete/unpushed Phase 1A despite the Phase 3 calendar window.
November 5/13/24 gates missed prerequisites; revised gate dates are required.
ADRs remain proposed and the writer prerequisite stays closed. Keep this checkpoint
local; no later-phase start or alternate-date push.
