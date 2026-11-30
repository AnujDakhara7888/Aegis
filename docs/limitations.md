# Current limitations

Milestone 2A supplies a local recorder-core library with signed sealing, not a
running service. It has an append-only log, payload store, open-run verifier,
derived index, conservative tail recovery, local Ed25519 keys, atomic manifests,
and expected-key sealed verification. There is no HTTP API, CLI, SDK, invoice demo,
replay, policy enforcement, kernel integration, or UI. Open-run verification
authenticates nothing by itself; a party able to rewrite the log can recompute the
chain.

The store establishes same-run backward parent existence, contiguous sequences,
hash links and referenced payload integrity. It does not establish source
authenticity or cross-event policy correctness. Callers must not mutate an
Event/map/pointer concurrently with encoding; Append clones its supplied input
before durable work. Strict decoder limits do not replace future HTTP body limits.
Payload storage is not encrypted or redacted and may expose sensitive content.

The recorder core assumes one process writer, a local filesystem and trusted host.
It has in-process per-run locks but no cross-process exclusion. It rescans each run
and every referenced blob before append, so no scale or performance claim is made.
Injected I/O failures and process-level tests do not prove power-loss behavior on
all filesystems. No multi-process, distributed transaction, universal
exactly-once, complete prompt-injection prevention or production-readiness claim.
An open run cannot detect deletion of a valid terminal suffix without a separately
trusted count/hash; the signed manifest provides that anchor for a sealed run.
A signed run still cannot prove recorder honesty, observation completeness,
or effects outside the instrumented boundary. No measured performance numbers exist.

Recorder keys are raw local files. There is no key rotation/revocation,
hardware-backed or encrypted private-key storage, external run inventory/anchoring,
or automatic orphan-blob collection. Whole-run or manifest deletion requires a
separately trusted inventory to detect.

Format changes require a version and ADR; downstream C/Python implementations must
match golden vectors. Python currently checks vectors only, not SDK behavior.

The owner supplied an external SBUnix checkout on November 13; its revision,
ABI, processes, syscalls, scheduler, allocator, filesystems, devices, QEMU recipe
and tests are documented in the [source intake](sbunix-source-audit.md). Ignored
userspace sources and an untracked build override are outside its pinned commit.
The November 15 [source-only bundle](../third_party/sbunix-source/README.md) now
preserves those local inputs alongside all tracked source files, with offline
hash/tree verification. Its trusted manifest is not a provenance signature, and
source preservation does not establish build reproduction or test acceptance.
RV64 compile-only probes passed with Homebrew Clang, but no working target linker
or clean source rebuild was established. The supplied prebuilt image reported
261/261 kernel assertions and 98/99 userspace programs passing, with `oom_test`
failing two assertions. The bounded [prebuilt observer](sbunix-source-audit.md#repeatable-prebuilt-baseline-observation--2026-11-16)
reproduces that failure with raw console/hash evidence; console summaries remain
untrusted and cannot satisfy source/toolchain or milestone acceptance.
Source-to-binary correspondence is unverified. There is
no Aegis process/run binding, capability, audit ring, trusted channel, privileged
reader or real denial test. No Aegis enforcement or resource budget is verified.

The proposed event/storage v2 formats are design work until permanent vectors and
implementations land. Existing v1 JSONL runs are not binary segments and must not
be described as satisfying the v2 segment contract.

The event v2 encoder/decoder and segment frame codec are implemented locally, but
there is no v2 filesystem writer, segment rotation, synchronized recovery, signed
incremental checkpoint, durably published v2 index, SQLite index, target-executed
C vector checker, or kernel producer. CRC32C detects framing damage; it is not authentication.

An independent [C canonical-v2 checker](../scripts/c/README.md) now passes host
fixture, malformed-input and boundary tests, including host sanitizers. It also
compiles against preserved SBUnix headers to an RV64 relocatable object, still
requiring linkage (including compiler-generated `memcpy`). This is not an encoder,
target fixture execution, source rebuild or kernel acceptance.
Host success does not satisfy the independent target C writer prerequisite.

The independent C header/record frame decoders now also pass host permanent-byte,
truncation, mutation and boundary tests. They validate framing CRC32C, canonical
events and stored hashes, with exact consumption and zero failure outputs. They
do not check segment/run history, whole-segment limits, blobs or signed state and
never authorize repair. No target execution or complete C segment verification
is established by those frame APIs; see the [checker scope](../scripts/c/README.md#segment-frames).

A separate C whole-segment API now checks header-bound run/sequence/hash history,
local ID uniqueness, source continuity and exact byte/record limits on the host.
It uses caller-supplied scratch with bounded quadratic comparisons and returns
zero count/hash on failure. It does not check cross-segment history, parent
existence, blobs or signed state. Header-only segments and valid deleted suffixes
remain unauthenticated. Host sanitizer/fixture success and RV64 compilation still
do not establish target acceptance, linking, a clean source rebuild or durability;
see [whole-segment scope](../scripts/c/README.md#whole-segments).

A separate C complete-run API now checks expected run binding, linked numbered
segments, global IDs, backward parents and source continuity on host byte images.
It retains per-segment limits and caller-bounded scratch, with quadratic total-run
comparisons, no allocation/I/O, zero count/hash on failure and unchanged inputs.
It does not check blobs/signatures, authenticate source identity or establish
durability; valid deleted suffixes remain undetectable. Host tests/sanitizers and
RV64 relocatables do not satisfy independent target execution. See
[complete-run scope](../scripts/c/README.md#complete-runs).

The read-only v2 cross-segment verifier checks supplied ordered images, global
IDs, backward parents and source continuity. It does not discover files, validate
blobs, authenticate a terminal anchor, or prove storage durability. Independently
constructed Go/Python segment fixtures are permanent; C/toolchain acceptance is
still incomplete. A valid suffix of an open run remains removable undetectably.

The separate read-only v2 filesystem verifier now discovers canonical numbered
segments and checks referenced blob sizes/SHA-256 without trusting an index. It
rejects symlinked authoritative paths and unsupported signed-state markers. It
requires a quiescent caller-selected directory, retains the whole run in memory,
and does not supply a snapshot, concurrent-host defense, durable blob publication,
writer, recovery or checkpoint authentication. Static filesystem checks do not
prove power-loss durability or prevent deletion of a valid terminal suffix.

The v2 index builder derives deterministic event locations in memory after full
segment/blob verification. It never reads or publishes an index file, authenticates
signed state or provides a snapshot. A cached terminal hash cannot detect removal
of a valid suffix: rebuilding reflects the remaining unauthenticated prefix.
Durable atomic index publication and expected-key signed-state rebuilds are still
unimplemented. The independent Go/C/Python writer acceptance gate remains in force.

The read-only v2 tail inspector identifies incomplete final record bytes and
verifies the retained run prefix in supplied images. It does not check blobs,
signed checkpoint bounds or filesystem state, and cannot authorize truncation or
prove a crash occurred. Partial headers are refused. Durable recovery and its I/O
fault tests remain unfinished; a valid deleted suffix remains undetectable without
an external anchor. No v1 behavior or permanent fixture is changed.

The filesystem tail inspector now discovers segments and verifies retained-record
blobs before reporting a local boundary. Incomplete bytes establish no authoritative
blob references. Signed-state markers remain unsupported, and any retained-record
or blob failure returns no partial report. This read-only API requires a quiescent,
exclusively owned tree and retains the run in memory. It changes no files, does not
authenticate checkpoint bounds, prove a crash occurred or authorize truncation.
Strict verification and index building still reject incomplete final records.

The independent C tail inspector now reports retained complete-run count/hash and
final-segment retained/incomplete bytes on host images. It rejects partial headers,
complete corruption and over-limit segments, returns zero report fields on errors
and performs no allocation, I/O or input mutation. It does not verify blob bytes,
authenticate checkpoint bounds, establish target execution/durability or authorize
repair. The independent target C writer prerequisite remains closed; see
[inspector scope](../scripts/c/README.md#retained-tail-inspection).
