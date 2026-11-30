# Project state

Updated: 2026-11-30 (America/New_York).

Current milestone: Phase 1A segmented recorder v2 is active and incomplete.
Runtime v1 signed sealing is complete at `035b23b`. The design correction,
event-v2 foundation and segment codec are retained as local commits `ad83cad`,
`1e60b85` and `778d27a`. Permanent independent segment fixtures and read-only
cross-segment verification were checkpointed at `3f0f52f` on October 29. Read-only
filesystem discovery and referenced-blob verification followed at `31c69d0`.
Read-only deterministic in-memory v2 index derivation followed at `a9cb4a9`.
Read-only byte-image tail inspection followed at `09cb3cf` and filesystem tail
inspection with retained-record/blob verification at `2e7944e`. Permanent-fixture-
seeded native reader fuzz validation followed at `01e0ba4`. Exact byte/record
segment-limit filesystem tests followed at `215fc15`. Proposed checkpoint
publication/recovery contracts followed at `9f97680`. Strict retained-history
corruption classification and partition acceptance followed at `73ad7dd`.
Multi-blob reader acceptance at streaming-size boundaries and the maximum payload
size followed at `f572e25`. Proposed append/blob/rotation transaction, retry
identity and I/O failure obligations followed at `ba2d8d4`; implementation is
unfinished.

The automation now permits a normal `origin/main` push only on 2026-11-05 if the
entire Phase 1A gate passes. The owner revised all phase dates on October 30 to
target completion by December 31, 2026; see the current schedule in
[roadmap](roadmap.md). The original November 8 gate in historical notes is
superseded. The November 5 gate was missed; no push was attempted. The November 30
independent-C-tail-inspection section started with a clean `main` at `a6a6482`,
twenty-five ahead and zero behind cached `origin/main`. Remote state was not refreshed
today; the last successful fetch was November 5.
Later phases require earlier phases to be complete and pushed. No later phase has
begun. Supplied SBUnix at `8aed0eb` and its separately identified local userspace
inputs are now preserved; target link/build support and independent C fixture
acceptance remain incomplete. See the [source intake](sbunix-source-audit.md).
Revised gate dates are needed; the current schedule permits no alternate-date push
or Phase 1B start while Phase 1A remains incomplete.

## Independent C retained-tail preparation — 2026-11-30

The actual America/New_York calendar window is Phase 3; earliest incomplete,
unpushed Phase 1A remains the only permitted work. November 5/13/24 gates missed
their prerequisites; revised gate dates are required. Preserved all twenty-five
local commits and the clean starting tree. No remote refresh, fresh divergence
claim, later-phase work or alternate-date push.

Added [C tail inspection](../scripts/c/README.md#retained-tail-inspection) and
eleven [host tests](../scripts/test_tail_inspect_c.py). It shares complete-run
history checks and returns retained count/hash and final-segment retained/incomplete
bytes only after verifying the entire retained prefix. It requires a complete
final header and rejects complete corruption, nonterminal truncation, invalid
retained history and over-limit segments, including a fragment after 10,000 records.
Reports are zero on failure; scratch is caller-bounded for complete retained events.
No allocation, I/O or input mutation. Existing strict C APIs retain their behavior.

Tests consume every permanent complete-run byte cut with pinned retained locations,
counts and hashes; generated four-event partitions, freshly hashed history attacks,
invalid lengths/CRC, exact scratch/byte/record limits, source identities and adapter
failures supplement them. Controls retain unavailable-blob and deleted-suffix
acceptance: inspection cannot authenticate checkpoints, verify blob bytes, prove a
crash, authorize repair or establish durability. No frozen format/fixture changed.

Section validation:

- `GOCACHE=/tmp/aegis-go-build-cache make check` passed formatting, all nine Go
  packages, race detection, vet and 88 Python tests. Normal/race Go results were
  cached. Log: `/tmp/aegis-tail-full-20261130.log`.
- All 52 C-focused tests passed Clang 22.1.7 AddressSanitizer/UndefinedBehavior-
  Sanitizer. Log: `/tmp/aegis-tail-sanitizers-20261130.log`.
- A separate instrumented eleven-test tail suite passed. LLVM line coverage is
  100% for the new inspector wrapper (6/6) and shared `check_run` helper (86/86).
  Tail-suite-only segment-core coverage is 71.55% lines (166/232), 76.85% regions,
  69.16% branches; this subset does not invoke the three existing public strict
  APIs. Their regressions pass above. No Go package changed for coverage.
  Evidence: `/tmp/aegis-c-tail-coverage-20261130-w62y07y2`.
- Verified-source compile probes passed on final C inputs with Clang 22.1.7:
  `/tmp/aegis-rv64-tail-20261130`. All three ABI/event/segment RV64 relocatables
  pass ELF header checks; the segment object still requires
  `aegis_check_event_v2_links` and `memcpy`. All 323 supplied identities at
  `8aed0eb` and the offline source bundle still verify.
- All 41 unique local Markdown file targets exist. A limited known-secret-pattern
  scan found no matches in 139 tracked/nonignored worktree files (private-key
  headers, AWS IDs, GitHub/OpenAI shapes and credential-bearing HTTP URLs only;
  not exhaustive). Frozen fixtures, Go/runtime/v1, source bundle, dependencies and
  Makefile are unchanged. Diff whitespace checks pass.

No working target linker was found in PATH or inspected Homebrew LLVM/RISC-V
executable paths. No link/target execution, clean source build, new QEMU observation
or complete milestone gate is claimed. Earlier failed/incomplete prebuilt baseline
observations remain unresolved. Working target linking/clean rebuilding, baseline
investigation and independent target C fixture acceptance still block the writer.
Durable segments/rotation/blobs, synchronized recovery/I/O faults, signed checkpoints
and durable index publication remain unfinished. ADRs stay proposed; keep this
passing section local. Revised gate dates are needed before pushing; no Phase 1B
start until Phase 1A completes and pushes.

## Independent C complete-run preparation — 2026-11-29

The actual America/New_York calendar window is Phase 3; earliest incomplete,
unpushed Phase 1A remains the only permitted work. November 5/13/24 gates missed
their prerequisites; revised gate dates are required. Started clean at `7160e79`,
twenty-three ahead of cached origin/main. During this section a separate run
committed the compile-probe harness as `1357d90`; preserved that work and validated
the combined tree. No remote refresh or current remote-divergence claim, later
phase, alternate-date push, tag, release or deployment.

Added the [C complete-run checker](../scripts/c/README.md#complete-runs), a
host-only adapter and eleven [tests](../scripts/test_run_verify_c.py). It checks
expected run binding, numbered/header/hash/recorder continuity, global unique IDs,
backward parents and source sequences keyed by enum and exact instance bytes.
Only a final header-only segment is accepted; each segment retains exact
16 MiB/10,000-record limits. Complete retained history errors take precedence over
a later partial record, and nonterminal truncation is corruption. Outputs are zero
on error; inputs are unchanged. Scratch holds borrowed spans and is caller-bounded
for the total run, with quadratic comparisons, no heap or I/O. Existing frame and
standalone-segment interfaces retain their narrower behavior; event links now also
expose a validated optional parent span. No frozen bytes or fixtures changed.

Tests consume permanent complete-run bytes and refuse the standalone boundary
fixture as a complete run. They cover every linked-fixture cut, all four-event
partitions, global ID/parent/source attacks with fresh hashes/CRCs, invalid boundary
headers, empty-segment rules, interleaved NUL/Unicode source lifetimes, scratch
exhaustion/reuse, exact segment limits and linked continuation beyond 10,000 total
records. Controls explicitly accept unavailable blobs and deleted valid suffixes:
there is no blob/signature/source-authentication/durability or repair claim.

Section validation:

- `GOCACHE=/tmp/aegis-go-build-cache make check` passed formatting, all nine Go
  packages, race detection, vet and 77 Python tests, including the separate
  compile-runner section's seven tests. Normal/race Go results were cached.
  No Go package changed for coverage.
- All 41 C-focused tests passed Clang 22.1.7 AddressSanitizer/UndefinedBehavior-
  Sanitizer. LLVM coverage for `segment_v2.c`: 100% lines/functions/regions
  (211/11/282), 97.03% branches (196/202); `event_v2.c`: 100% lines/functions,
  99.57% regions, 97.70% branches. Coverage is regression evidence, not exhaustive
  proof. Evidence: `/var/folders/qj/g2f038d96gldj_3p3wx0m_r80000gn/T/aegis-c-run-evidence-20261129-n64puqzy`.
- The supplied checkout still matches all 323 source identities at `8aed0eb`;
  offline bundle verification passes. Both final C cores compiled against
  verified extracted libc headers to ELF64 little-endian RV64/LP64 relocatables
  using freestanding strict C11, warnings as errors and medany. Event core still
  requires `memcpy`/`memset`; segment core requires
  `aegis_check_event_v2_links`/`memcpy`. Evidence:
  `/tmp/aegis-c-run-rv64-20261129-qp7pye78`.
- The newly committed compile runner also passed on the final inputs, preserving
  all three ABI/event/segment RV64 objects and identities in
  `/tmp/aegis-rv64-run-checker-20261129`. No target linker was found in the
  inspected LLVM/Homebrew/Rust/Downloads paths. No link/execution, clean source
  rebuild or new QEMU observation is claimed. Earlier failed/incomplete prebuilt
  baseline observations remain unresolved.

All 40 local Markdown file targets exist. Limited known-secret-pattern
scans found no matches in 138 tracked/nonignored worktree files, 323
archived sources and 305 reachable historical blobs (private-key headers,
AWS IDs, GitHub/OpenAI token shapes and credential-bearing HTTP URLs only; not
exhaustive). Runtime/v1, permanent fixtures, source bundle, dependencies and
Makefile are unchanged by this section. Diff whitespace checks pass; the full
milestone gate remains incomplete.

Working target linking, clean rebuilding, baseline investigation and independent
target C event/segment fixture acceptance remain prerequisites. Phase 1A still
needs durable writer/rotation/blobs, synchronized append/recovery/I/O faults,
signed checkpoints and durable index publication. ADRs remain proposed and the
writer gate stays closed. Keep this passing section local; revised gate dates are
needed before a push. No Phase 1B start before Phase 1A completes and pushes.

## Independent C whole-segment preparation — 2026-11-26

The actual America/New_York calendar window is Phase 3; work remains in earliest
incomplete, unpushed Phase 1A. The November 5/13/24 gates could not pass their
prerequisites; revised gate dates are required. Preserved all twenty-two local
commits, v1 behavior and permanent fixtures. No remote refresh or fresh divergence
claim, later-phase implementation or alternate-date push.

Added [C whole-segment verification](../scripts/c/README.md#whole-segments), a
host-only adapter and eleven [host tests](../scripts/test_segment_verify_c.py).
Alongside independent C frame/canonical/CRC/hash checks, it checks header-bound
run/recorder/hash continuity, local event-ID uniqueness, exact source lifetimes
and source sequences, and the 16 MiB/10,000-record limits. Scratch capacity is
caller-supplied; exhausted capacity fails closed. Bounded quadratic comparisons,
borrowed input spans, no heap/I/O/input mutation, and zero count/hash on errors.
Event validation now exposes borrowed link fields only after complete canonical
validation; existing C event/frame interfaces remain supported.

Tests consume all three permanent fixtures directly and check every segment-byte
cut, valid retained prefixes, rehashed/rechecksummed semantic attacks, interleaved
source enum/instance lifetimes (including NUL and Unicode bytes), counter and
scratch exhaustion/reuse, complete corruption before partial tails, and exact
byte/record limits. Controls explicitly accept external parents, unavailable blobs,
arbitrary prior anchors and deleted valid suffixes: this is single-segment context,
not cross-segment, parent/blob/signature verification, source authentication or
repair authorization. No frozen format or fixture was changed.

Section validation:

- `GOCACHE=/tmp/aegis-go-build-cache make check` passed formatting, all nine Go
  packages, race detection, vet and all 59 Python tests. Normal/race Go results
  were cached. No Go package changed for coverage.
- All 30 C-focused tests passed Clang 22.1.7 AddressSanitizer/UndefinedBehavior-
  Sanitizer. LLVM host coverage: `segment_v2.c` 100% lines/functions/regions/branches
  (136/10/164/114); `event_v2.c` 100% lines/functions, 99.57% regions, 97.70%
  branches. Evidence: `/tmp/aegis-c-segment-coverage-20261126-ngqnoapb`.
  Coverage is regression evidence, not exhaustive proof.
- Supplied checkout identities still match all 323 files at `8aed0eb`; offline
  bundle verification passes. Both final C cores compiled in an isolated verified
  source extraction using Clang 22.1.7, RV64/LP64/medany, freestanding C11 and
  strict warnings. ELF headers confirm little-endian 64-bit RISC-V relocatables.
  Event core requires `memcpy`/`memset`; segment core requires
  `aegis_check_event_v2_links` and `memcpy`. Evidence:
  `/tmp/aegis-c-rv64-20261126-3_5h26hy`.
- No target linker was found in inspected LLVM/Homebrew/Downloads locations.
  No target link/execution, clean SBUnix rebuild or new QEMU result is claimed.
  The previous failing/incomplete prebuilt baseline remains unresolved.

All 36 unique local Markdown file targets exist. Limited known-secret-pattern
scans found no matches in 133 tracked/nonignored worktree files, 323 archived
sources and 287 reachable historical blobs (private-key headers, AWS IDs,
GitHub/OpenAI token shapes and credential-bearing HTTP URLs only; not exhaustive).
Go/runtime/v1, all permanent fixtures, the source bundle, dependencies and build
configuration are unchanged. Diff whitespace checks pass. This section does not
complete the full milestone gate.

Working target linking/clean rebuilding, baseline investigation and independent
target C event/segment acceptance remain prerequisites. Complete-run C context
also remains open. Then Phase 1A needs durable writer/rotation/blobs, synchronized
append/recovery/I/O faults, signed checkpoints and durable index publication.
ADRs remain proposed; writer gate stays closed. Keep the passing section local;
no push, tag, release, deployment or later phase. Revised gate dates are needed.

## Independent C segment-frame preparation — 2026-11-25 through 2026-11-26

The calendar window is Phase 3, but incomplete, unpushed Phase 1A remains the only
permitted work. Work began November 25 and finalized November 26; the checkpoint
uses Git's native current date. The November 5/13/24 gates could not pass; revised
gate dates are required. Preserved all twenty-one local commits. No remote refresh
or claim about current origin divergence, later-phase implementation or
alternate-date push.

Added independent [C header/record frame decoders](../scripts/c/README.md#segment-frames),
a host-only batch adapter and ten [host tests](../scripts/test_segment_v2_c.py).
Header checks cover magic/version, bounded run IDs, positive counters and CRC32C.
Record checks cover bounded framing, CRC32C, C canonical validation and the stored
domain-separated event hash. The API reads one frame, reports its consumed length,
ignores trailing bytes and returns zero outputs on failure. No heap allocation,
I/O, input mutation or fixture regeneration. Incomplete framing is distinct from
complete corruption; neither result authorizes filesystem repair.

Tests consume the frozen headers/records directly from all three permanent segment
fixtures, checking exact consumption from full segments and trailing data. They
check every frame truncation and single-bit mutation, repaired-CRC canonical/hash
attacks, length/ID/counter/time limits, canonical hash-padding/attribute boundaries
and malformed host batches. A deliberate contradictory-history control passes its
individual frame check, documenting that this is not segment/run verification.
Run binding, sequence/hash continuity, IDs/parents/sources, segment byte/record
limits, blobs and checkpoints still require separate verification.

Section validation:

- `GOCACHE=/tmp/aegis-go-build-cache make check`: formatting, all nine Go packages,
  race detection, vet and all 48 Python tests passed. Go normal/race results were
  cached. No Go package changed for coverage.
- All ten new tests passed with Clang 22.1.7 AddressSanitizer and UndefinedBehavior-
  Sanitizer. LLVM host coverage for `segment_v2.c`: 100% lines, functions, regions
  and branches (72 lines, 6 functions, 98 regions, 70 branches). Evidence:
  `/tmp/aegis-c-frame-coverage-20261125-udh1a9k7`. Coverage is not exhaustive proof.
- The actual supplied checkout still matches all 323 identities at `8aed0eb`;
  offline source-bundle verification passes. In an isolated verified extraction,
  both C cores compiled with Clang 22.1.7 and audited freestanding RV64/LP64/medany
  flags against preserved libc headers. `llvm-readelf` confirms ELF64 little-endian
  RISC-V relocatables; the frame object requires `aegis_check_event_v2` and the
  event object still requires compiler-generated `memcpy`. Commands/object headers
  are in `/tmp/aegis-c-rv64-20261125-f9cv63bh`.
- No target linker was found in the inspected LLVM/Homebrew tool locations.
  No target link/execution, clean kernel rebuild or new QEMU run is claimed;
  the earlier failing/incomplete prebuilt baseline remains unresolved.

All 34 unique local Markdown file targets exist. Limited known-secret-pattern scans
found no matches in 131 tracked/nonignored worktree files, 323 archived sources and
277 reachable historical blobs: private-key headers, AWS IDs, GitHub/OpenAI token
shapes and credential-bearing HTTP URLs only, not exhaustive. Runtime/v1, all
permanent fixtures, supplied source bundle, dependencies and existing build
configuration are unchanged. Whitespace checks pass. The full milestone gate is
not complete.

Working target linking/clean rebuilding, baseline investigation and independent
target C event plus complete-segment acceptance remain prerequisites. Then Phase
1A still needs durable writer/rotation/blob publication, synchronized recovery/I/O
fault tests, signed checkpoints and durable index publication. ADRs remain proposed
and the writer gate stays closed. Keep this section local; no push, tag, release,
deployment or later phase. Revised milestone gate dates are needed.

## Independent C canonical fixture preparation — 2026-11-24

Today is the Phase 2 gate, but Phase 1A remains incomplete and unpushed, preventing
Phase 1B and Phase 2 from starting or passing. The November 5/13 gates were missed;
revised gate dates are required. No alternate-date push or later-phase catch-up.
Preserved all twenty local commits and the clean starting tree. No remote refresh;
cached divergence is not a claim about current origin state.

Added the independent [C canonical-v2 checker](../scripts/c/README.md), its host
batch adapter and nine [host tests](../scripts/test_event_v2_c.py). C parses the
versioned canonical layout and computes the domain-separated SHA-256 directly.
It validates structural limits, IDs, enums, presence, positive counters/process,
Unicode scalar encoding, payload references and sorted unique bounded attributes.
It allocates no heap, changes no input and returns zero digest on errors. It does
not verify history, blobs, segment framing, source identity or policy decisions.
The batch adapter is test infrastructure, not the product CLI or a host channel.

Tests consume all three permanent canonical fixtures and canonical bodies sliced
directly from permanent segment fixtures, comparing their frozen hashes. They
also cover every canonical fixture truncation, trailing bytes, malformed versions/
enums/presence/lengths/UTF-8, all assigned enums, IDs and optional text boundaries,
payload limits, attribute sorting/duplicates/exact byte budget, SHA-256 block and
padding boundaries, integer extremes and bounded batch framing. No fixture or
format was regenerated or changed. Host C is preparatory evidence only.

Section validation:

- `GOCACHE=/tmp/aegis-go-build-cache make check`: formatting, all nine Go packages,
  race detection, vet and 38 Python tests passed. The first full run executed Go
  normal/race tests; the final run reused cached Go results. Host C11 compilation
  is now a documented requirement of `make check`; `CC` selects the compiler.
- All nine new tests also passed with Homebrew Clang 22.1.7 AddressSanitizer and
  UndefinedBehaviorSanitizer. LLVM instrumented host coverage for `event_v2.c`:
  100% lines/functions, 99.55% regions, 97.65% branches. Evidence under
  `/tmp/aegis-c-coverage-20261124-6g0skkw0`. No Go package changed for coverage.
- The actual supplied checkout still matches all 323 pinned identities; offline
  bundle verification passed. Compiled the final checker against preserved libc
  headers in `/tmp/aegis-c-rv64-20261124-xxkm0o8e`, with the audited RV64/LP64 flags,
  freestanding Clang and strict warnings. `llvm-readelf` confirms ELF64 little-endian
  RISC-V relocatable; `llvm-nm` reports a compiler-generated unresolved `memcpy`.
  No target link/execution, clean kernel build or QEMU acceptance was performed.
- All 30 unique local Markdown file targets exist. A limited known-secret-pattern
  scan found no matches in 127 tracked/nonignored worktree files, all 323 archived
  sources and 266 reachable historical blobs: private-key headers, AWS access IDs,
  GitHub/OpenAI token shapes and credential-bearing HTTP URLs only, not exhaustive.
  Runtime/v1, all permanent fixtures, source bundle, dependencies and Makefile are
  unchanged. Diff whitespace checks passed.

Working target linker/clean rebuilding, independent target C event/segment fixture
acceptance and investigation of the earlier failing/incomplete prebuilt baseline
remain open. ADRs 0006/0007 stay proposed; the v2 writer prerequisite is unchanged.
Durable numbered segments/rotation, safe blob publication, synchronized recovery
and I/O fault tests, signed checkpoints and durable signed-state index publication
are unfinished. Keep the passing section local; no push, tag, release, deployment
or later phase. The November 24 Phase 2 gate cannot pass its prerequisites.

## Repeatable prebuilt baseline observation — 2026-11-16

Remained within earliest incomplete, unpushed Phase 1A, despite the Phase 2
calendar window. Source availability and byte preservation are resolved. Target
linking/clean rebuilding, independent target C fixture acceptance and remaining
v2 durability implementations are not. November 5/13 gates were missed; revised
gate dates are required. No alternate-date push or later-phase start.

Added the [bounded prebuilt observer](../scripts/observe_sbunix_baseline.py) and
nine [observer tests](../scripts/test_sbunix_baseline.py). Exact audited artifact
hashes are mandatory. QEMU uses snapshot disk writes, no guest input/NIC/monitor,
128 MiB RAM and one hart. New private output directories hold raw console and
JSON command/hash/count/termination evidence. Time/output are bounded, the process
is terminated/reaped, and failed/incomplete/ambiguous summaries fail closed.
Console counts remain untrusted observations: source-to-binary verification and
milestone acceptance are always explicitly false. No kernel feature was added.

Actual QEMU 11.1.1 observations, both exit 1 with unchanged input artifact hashes:

- `/tmp/aegis-sbunix-baseline-20261116`: reached shell in 23.957 seconds, 52,457
  captured bytes; 261/261 kernel assertions and 98/99 user programs. The same two
  `oom_test` assertions failed; init reported its status 256. Console SHA-256
  `0c72625727fa86f34198605783277f9b8f80e2e845cf4815b2e84c5edf63e9e8`.
  Final parser reassessment of unchanged raw bytes is saved in `reassessment.json`.
  During validation, corrected a parser false positive on a passing description
  containing “without panic”; a regression now covers it and actual panic syntax.
- `/tmp/aegis-sbunix-baseline-20261116-verified`: hit the 45-second bound during
  `usertests` at its fork/exec/wait section. No final user summary or shell marker;
  explicitly incomplete. Kernel assertions and the same OOM failures were already
  emitted. Console SHA-256
  `b075ee36f40ed796111279c0680fd027f67e4408c698b5aa85cecf4bb28f69b7`.
  No root cause or passing/reproducible baseline is claimed. Do not extend a timeout
  merely to hide a failure or equate reaching a shell with successful tests.

The [source audit](sbunix-source-audit.md#repeatable-prebuilt-baseline-observation--2026-11-16)
cites the 8,192-page/256-child test bounds and the kernel's fixed 128 MiB memory
boundary. These suggest a test-assumption investigation in a clean build, not a
proven explanation of the prebuilt results. No assertions were weakened, QEMU RAM
was not reduced below the kernel's fixed bound, and supplied source was untouched.

Section validation: `GOCACHE=/tmp/aegis-go-build-cache make check` passed formatting,
all nine Go packages, race detection, vet and 29 Python tests (six existing vector,
seven source-bundle, seven source-checkout and nine observer tests). Normal/race Go
results were cached. The observer tests cover synthetic evidence parsing, missing/
duplicate/reordered/malformed summaries, failure markers, timeout/output limits,
child termination/reaping including SIGTERM resistance, pinned-input rejection,
no-overwrite output, artifact mutation and early nonzero exit. They are not SBUnix
execution tests. No changed Go package exists for coverage. A real QEMU failure is
expected here and remains a prerequisite blocker, not a passing milestone check.

The actual checkout still matches all 323 pinned identities; offline bundle
verification passes. All 25 unique local Markdown file targets exist. A limited
known-secret-pattern scan found no matches in 122 tracked/nonignored worktree files
and all 323 archived sources (private-key headers, AWS access IDs, GitHub/OpenAI
token shapes and credential-bearing HTTP URLs only; not exhaustive). Runtime/v1,
permanent fixtures, source bundle, dependencies and Makefile are unchanged; diff
checks pass. No remote refresh or fresh remote divergence claim. Keep this section
local; no push, tag, release, deployment or later phase.

## Preserved SBUnix source bytes — 2026-11-15

Work remains in incomplete, unpushed Phase 1A despite the Phase 2 calendar window.
The November 5/13 gates were missed; revised gate dates are required. No later
phase or alternate-date push is permitted. Started at `a5c4d2d`, seventeen ahead
of cached `origin/main`, without a remote refresh. A concurrent automation run
completed the separate checkout-identity section below as local commit `0a6222a`;
that valid work is retained. Bundle tests also require both manifests to agree.
The checkout checker's hashing now uses bounded reads to retain the documented
Python 3.10 floor instead of the Python 3.11-only `hashlib.file_digest` API.

The [source-only bundle](../third_party/sbunix-source/README.md) preserves all 323
audited files (1,297,923 source bytes): 202 tracked files at the supplied revision,
120 ignored userspace sources and `Makefile.local`. Local inputs remain explicitly
outside that revision. The 377,822-byte archive includes the supplied MIT license
and excludes generated artifacts. Its SHA-256 is
`9b7bb3b0122c44e60f8fc225a789039d365537edf37dc14084f7b1b4bdc2c020`.
Every archived file matches the external supplied source byte-for-byte; the original
local-source inventory hash and supplied Git revision/tree also match.

The [offline verifier](../scripts/verify_sbunix_source.py) checks bounded inputs,
strict manifest fields/paths, file counts/sizes/modes, bounded decompression,
regular-file membership/order, SHA-256, tracked Git blobs and the reconstructed Git
tree. It never extracts, executes source code or writes files. The manifest is
trusted repository input, not a signature or independent provenance attestation.
The archive normalizes container metadata; no source or Git date was rewritten.
Optional third-party packages/tools remain outside the preserved default C inputs.

Seven [bundle tests](../scripts/test_sbunix_bundle.py) pass, including malformed
schemas, duplicate keys/paths, unsafe paths/links/special files, missing/extra or
reordered members, corruption/truncation, content/Git-identity mismatches, resource
bounds, CLI exit behavior and unchanged bundle files. Tests use the pinned source
archive without regenerating it and run offline through `make check`.

Section validation: `GOCACHE=/tmp/aegis-go-build-cache make check` passed formatting,
all nine Go packages, race detection, vet and 20 Python tests (six existing vector
checks, seven bundle and seven checkout tests; Go results cached). An isolated
extraction under
`/tmp/aegis-sbunix-preserved-08d_sair` compiled both the existing ABI probe and actual
preserved `kernel/syscall.c` with Homebrew Clang 22.1.7 and `-Wall -Werror` for RV64;
both objects were checked as ELF64 little-endian RISC-V relocatables. This is still
compile-only evidence: no target linker, clean build, C vector execution, QEMU
acceptance or complete milestone gate is claimed. No Go package changed for coverage.

All 23 unique local Markdown targets exist. A limited known-secret-pattern scan
found no matches in 120 tracked/nonignored worktree files and all 323 decompressed
archived files (private-key headers, AWS IDs, GitHub/OpenAI token shapes and
credential-bearing HTTP URLs only; not exhaustive). Existing runtime, dependencies,
build configuration and permanent fixtures are unchanged; diff checks passed.

Source-byte preservation is now resolved. Working target link/clean rebuild support,
investigation of the observed `oom_test` failures and independent C fixture
acceptance remain open. Durable v2 writer/rotation/blobs, synchronized recovery and
I/O fault tests, signed checkpoints and durable signed-state index publication
remain unfinished. Keep this section local; no push, release, tag or deployment.

## Repeatable supplied-source identity — 2026-11-15

The America/New_York calendar window is Phase 2, but incomplete, unpushed Phase 1A
remains the only permitted work. November 5 and November 13 gates were not passed;
revised gate dates are needed. No alternate-date push or later-phase start.

Added a versioned [source identity manifest](sbunix-source-manifest.json) for the
supplied `8aed0eb` revision: 202 tracked files, 120 ignored userspace files and
`Makefile.local`, with per-file path, origin, size, executable flag and SHA-256.
A [read-only checker](../scripts/check_sbunix_source.py) requires identical source
revision and inventory, rejects tracked changes and static symlink/nonregular
entries, and detects added/missing/renamed/changed scoped files without source or
index writes. The [audit](sbunix-source-audit.md) defines scope and exclusions.
The real supplied checkout matches all 323 entries. No source file was modified.

Seven checkout tests cover deterministic identity and unchanged source/index
snapshots, ignored data/override changes, missing/extra/renamed files, staged and
unstaged tracked changes, revision drift, symlinks, FIFOs, executable changes,
excluded artifacts, wrong roots and manifest mismatch. They test inventory logic,
not kernel execution. The manifest does not preserve source bytes, pin external
tools/environment or prove source-to-binary correspondence. Source preservation
is handled separately; working target link/rebuild support, the observed failing
`oom_test` baseline and independent target C vector acceptance remain open.
The writer/rotation/blob/recovery/checkpoint/durable-index items remain incomplete.

Section checks passed: the actual 323-file source identity, seven focused checkout
tests, and `GOCACHE=/tmp/aegis-go-build-cache make check` (formatting, nine Go
packages, race detection, vet and 20 Python tests: six existing vector checks,
seven checkout tests and seven bundle tests from the concurrent preservation run).
Normal/race Go results were cached. No v1/runtime code,
permanent fixture, dependency, format or supplied SBUnix file changed. No changed
Go package exists for coverage. No kernel/QEMU execution or complete milestone
gate is claimed by this section. Keep this checkpoint local; no push, tag, release,
deployment or later phase.

## Owner-supplied SBUnix source intake — 2026-11-13

After the initial gate assessment below, the owner supplied
`/Users/anujdakhara/Downloads/os`. Inspected actual revision
`8aed0ebd2f921f5cbcaf95ec2a962a570f638700`, its ABI, processes/lifetimes, syscalls,
user-copy helpers, scheduler, allocator, filesystems, devices, QEMU recipe and
tests. The [source audit](sbunix-source-audit.md) cites paths/lines and separates
202 unchanged tracked files from 120 ignored userspace source files and an
untracked local build override. Source availability is no longer the blocker.
No supplied file was modified. Phase 1A remains the earliest incomplete phase;
no Phase 1B implementation has begun.

Added a compile-only [RV64 ABI probe](../scripts/sbunix_abi_probe.c), not an
event/segment C checker. Homebrew Clang 22.1.7 compiled the probe and the actual
supplied `kernel/syscall.c` to RV64 ELF objects. The expected GNU toolchain and
a target ELF linker were not found; a separate link probe selected the host
linker and failed with `ld: unknown options: -Bstatic`. No full source rebuild or
independent target C fixture acceptance is claimed.

QEMU 11.1.1 booted the supplied prebuilt image with snapshot writes, no NIC,
serial stdio and only its block device. It reached the shell after reporting
261 kernel assertions passed, zero failed, but only 98/99 userspace programs
passed: `oom_test` failed sbrk/fork exhaustion assertions and exited with status
256. Source-to-binary correspondence and root cause are unverified. Kernel and
disk hashes were unchanged; the audit records exact hashes and configuration
differences from the source recipe. This is a failing observed baseline, not
Aegis kernel enforcement, clean reproduction or a complete milestone gate.

The shared console permits userspace output on kernel UART TX, and UID/GID are
single-user stubs. No audit ring, privileged reader or trusted channel was found.
Transport/capability ADRs remain proposed. Revised gate dates are still needed;
keep the section local. Required next work: reproducible/versioned userspace and
build inputs, a working target linker/toolchain, independent C vector acceptance,
then the remaining Phase 1A durable writer/recovery/checkpoint/index work. No push,
tag, release, deployment or later phase.

Section validation: `GOCACHE=/tmp/aegis-go-build-cache make check` passed formatting,
all nine Go packages, race detection, vet and six Python/vector tests; normal/race
Go results were cached. The checked-in ABI probe compiled for RV64 and its ELF
class/endianness/machine/type were checked with `llvm-readelf`. A native host-target
negative check failed at the explicit RV64 guard and produced no object. Actual
supplied syscall code compiled with `-Wall -Werror`. No changed Go package exists
for coverage, and all permanent fixtures, Go/runtime code, dependencies and existing
Python vector checks are unchanged. These are section checks, not C fixture
acceptance or a complete milestone gate.

Local Markdown targets passed (16 unique targets). All 29 initial source line
ranges cited in the audit exist in the supplied files. A limited known-secret-
pattern scan found no matches in 111 tracked/nonignored worktree files (private-
key headers, AWS access IDs, GitHub/OpenAI token shapes and credential-bearing
HTTP URLs only; not exhaustive detection). Diff whitespace checks passed.

## Phase 1B gate assessment — 2026-11-13

This earlier assessment preceded the owner's source attachment. The intake above
supersedes its missing-source statements; its incomplete-phase/push decision holds.

**Blocked at prerequisites; no push. Revised gate dates are needed.** Today is
the Phase 1B gate date in America/New_York. Phase 1A remains incomplete and
unpushed after its missed November 5 gate, so no Phase 1B implementation or
later-phase work may begin. No applicable AGENTS.md, submodule, supplied SBUnix
source/revision, C source/header or target QEMU/toolchain build/test support was
found in the checkout or adjacent source/build inventory. Independent C fixture
acceptance on genuine supplied SBUnix tooling still blocks the v2 writer.

Remaining Phase 1A implementations are durable numbered segments/rotation, safe
blob publication, synchronized append/recovery with partial-write, sync-failure
and lost-response tests, signed checkpoints and durable index publication with
signed-state rebuilds. No new runtime defect or useful ungated implementation
section was established. Preserve existing local commits, v1 behavior, frozen
formats and all permanent fixtures. No simulated kernel substitute is permitted.

`GOCACHE=/tmp/aegis-go-build-cache make check` passed formatting, all nine Go
packages, race detection, vet and six Python/vector tests. Normal and race Go
package results were cached. Local Markdown targets passed (14 unique targets).
A limited known-secret-pattern scan found no matches in 109 tracked/nonignored
worktree files and 227 unique reachable historical blobs: private-key headers,
AWS access IDs, GitHub/OpenAI token shapes and credential-bearing HTTP URLs only,
not exhaustive credential detection. Runtime/test/fixture preservation and
staged/unstaged diff whitespace checks passed. This documentation-only assessment
has no changed Go package for coverage. Genuine C/kernel/QEMU/end-to-end checks and v2 writer,
recovery and checkpoint acceptance cannot run without the missing source/support
and implementations. These results do not constitute a complete milestone gate.
No remote refresh or fresh divergence claim is made; last successful fetch was
November 5. Keep this documentation checkpoint local; no push, tag, release,
deployment or later phase.

## Missed-gate append and rotation contract — 2026-11-09

The calendar window is Phase 1B, but incomplete, unpushed Phase 1A remains the
only permitted work. Read memory, all seven required project documents and
relevant durability/event/storage/sealing/transport ADRs. No applicable AGENTS.md,
submodule or actual supplied SBUnix source/revision and target build/test support
was found in the checkout or adjacent source/build inventory. Independent C
acceptance still blocks the v2 writer. November 5 was missed; revised gate dates
are needed, with no alternate-date push or later-phase start authorized.

Added the proposed [append, blob and rotation contract](v2-append-contract.md).
It defines producer-field retry identity before new recorder metadata/rotation,
checked size/count preflight preserving exact-limit acceptance, sequence exhaustion,
reuse of a valid empty final segment, verified no-clobber blob/header publication,
file/directory synchronization and retention of complete unacknowledged frames.
A failure matrix specifies future short-write, sync, publication, reopen and
response-loss tests, including retries at rotation boundaries. Storage, recovery
and ADR 0007 now link to the same contract.

This is design work. Writer API details, staging namespace, host publication
primitives and all writer/recovery implementations and fault tests remain open.
No tests were added for unimplemented behavior. ADR 0007 remains proposed; no
runtime code, dependencies, frozen formats or permanent fixtures changed. Current
readers still reject all signed-state markers and perform no repair.

| Command/check | Result |
|---|---|
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed formatting, all 9 Go packages, race detection, vet and 6 Python/vector tests; normal and race tests executed without cached package results |
| Local Markdown target existence audit | Passed; 14 unique local targets |
| Limited worktree known-secret-pattern audit | No findings in 109 tracked/nonignored files; private-key headers, AWS access IDs, GitHub/OpenAI token shapes and credential-bearing HTTP URLs only |
| `git diff --exit-code HEAD -- internal testdata scripts Makefile go.mod` | Passed; implementation, tests, all permanent fixtures and build/dependency files unchanged |
| `git diff --check`; staged whitespace check | Passed |

Environment remains Go 1.26.2 darwin/arm64 and Python 3.14.5. No changed Go package
exists, so changed-package coverage is not applicable. The known-pattern audit is
limited, not exhaustive detection. No mutation fuzzing, history secret scan, fresh
remote check, unavailable C/kernel/QEMU execution or full milestone gate is claimed
for this documentation section. Phase 1A still requires durable segments/rotation,
safe blob publication, synchronized append/recovery with I/O fault tests, signed
checkpoints and durable signed-state index publication, plus independent C
acceptance on the supplied source/toolchain. Keep the checkpoint local. No push,
tag, release, deployment or later phase.

## Missed-gate multi-blob reader acceptance — 2026-11-08

The calendar window is Phase 1B, but incomplete, unpushed Phase 1A remains the only
permitted work. Re-read memory, the seven required project documents and relevant
durability/event/storage/sealing/transport ADRs. No applicable AGENTS.md, submodule
or actual supplied SBUnix source/revision and target build/test support was found
in the checkout/adjacent source-build inventory. Independent C acceptance still
blocks the v2 writer. Revised gate dates are needed; no alternate-date push or
later-phase start is authorized.

Added `TestReferencedBlobSetBoundaries`: eight events reference absent, empty,
one-byte, 32 KiB-minus-one, 32 KiB, 32 KiB-plus-one and 1 MiB binary payloads,
including a repeated maximum-sized reference. One-, four- and eight-segment layouts
must yield eight events, six distinct referenced blobs, exact index locations and
matching strict/tail reports. A forged cache and unreferenced blob cannot alter
the results. A three-byte incomplete final record preserves every complete
reference and the exact retained boundary.

For each distinct blob, missing, same-size changed, short and long variants are
rejected (same-size changes/shortening do not apply to empty bytes). All 66 damaged
blob cases require zero results from Verify, BuildIndex and InspectTail on complete
segments, then zero inspection beside a partial final record: 264 failing API calls.
Snapshots require unchanged names, modes, link targets and contents on success and
failure. No defect was found. These generated stress inputs supplement permanent
independent fixtures; they do not test safe publication, synchronization or recovery.
Production code, v1 behavior and all permanent fixtures remain unchanged.

| Command/check | Result |
|---|---|
| `gofmt -w internal/verifyv2/blobs_test.go`; focused `GOCACHE=/tmp/aegis-go-build-cache go test -count=1 -timeout=30s -run TestReferencedBlobSetBoundaries -v ./internal/verifyv2` | Passed all 3 layouts and 66 damaged-blob cases |
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed formatting, all 9 Go packages, race detection, vet and 6 Python/vector tests; 8 unchanged Go packages cached |
| `GOCACHE=/tmp/aegis-go-build-cache go test -count=1 -timeout=30s -coverprofile=/tmp/aegis-20261108-coverage.out ./internal/verifyv2` | Passed uncached; statement coverage 91.8%; Verify, BuildIndex, InspectTail, verifyReport and verifyBlobs 100% |
| Local Markdown target existence audit | Passed; 13 unique local targets |
| Limited worktree known-secret-pattern audit | No findings in 108 tracked/nonignored files; private-key headers, AWS access IDs, GitHub/OpenAI token shapes and credential-bearing HTTP URLs only |
| Frozen-fixture/v1 diff and whitespace checks | Passed; all permanent fixtures and production Go unchanged |

Environment remains Go 1.26.2 darwin/arm64 and Python 3.14.5. The known-pattern
secret audit is limited, not exhaustive detection. No mutation fuzzing, history
scan, fresh remote check or unavailable C/kernel/QEMU
execution is claimed for this test-only section. Phase 1A remains incomplete:
durable segments/rotation, safe blob publication, synchronized append/recovery and
I/O fault tests, signed checkpoints and durable signed-state index publication
remain unfinished. Keep the checkpoint local; no push, tag, release or deployment.

## Missed-gate reader correction — 2026-11-07

The calendar window is Phase 1B; incomplete, unpushed Phase 1A remains the only
permitted work. Re-read memory, all required project docs and relevant ADRs.
No applicable AGENTS.md, submodule or genuine supplied SBUnix source/revision and
target build/test support was found in the checkout/adjacent build inventory.
Independent C acceptance still blocks the v2 writer. Revised gate dates are needed.

New filesystem acceptance tests exposed 19 cases where strict verification returned
`ErrTruncated` before checking complete retained records for global parent, ID or
source-history corruption. `segment.VerifyRun` now inspects the retained prefix
before classifying a final truncation. Complete invalid history returns `ErrCorrupt`
with no partial result; a valid prefix with a partial tail still returns
`ErrTruncated`. The bounded recheck uses the complete prefix, so it does not recurse
on the truncated image. Standalone segment verification keeps its contextual limits.
Neither path repairs files or authenticates an open terminal state.

Tests use the linked permanent fixture's three events across all four segment
partitions: four controls reproduce its exact logical events/hashes, 72 invalid
cases recompute all event hashes/checksums and add a forged empty cache with or
without a partial suffix, and 12 controls distinguish source enum/instance/lifetime.
All failure cases exercise filesystem Verify, BuildIndex and InspectTail, require
zero results and compare unchanged filesystem snapshots. Three direct byte-image
regressions check corruption precedence and unchanged images. Generated layouts
supplement the permanent independent bytes; no frozen fixture or v1 code changed.

| Command/check | Result |
|---|---|
| Focused `go test -count=1 -timeout=30s -run TestHistory ./internal/verifyv2` with the cache below | All 88 filesystem cases passed after the fix; 19 cases reproduced the defect before it |
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed formatting, all 9 Go packages, race detection, vet and 6 Python/vector tests; unchanged packages cached |
| `GOCACHE=/tmp/aegis-go-build-cache go test -count=1 -timeout=30s -coverprofile=/tmp/aegis-20261107-coverage.out ./internal/segment ./internal/verifyv2` | Passed; statement coverage 93.7% / 91.8%; VerifyRun, byte-image/filesystem InspectTail, Verify and BuildIndex 100% |
| `GOCACHE=/tmp/aegis-go-build-cache go test -run='^$' -fuzz='^FuzzVerifyRunTail$' -fuzztime=15s -parallel=2 -timeout=2m ./internal/segment` | Passed; 331,091 reported executions, no failing corpus; bounded observation, not exhaustive proof or a benchmark |
| Local Markdown target existence audit | Passed; 13 unique local targets |
| Limited worktree known-secret-pattern audit | No findings in 107 tracked/nonignored files; private-key headers, AWS access IDs, GitHub/OpenAI token shapes and credential-bearing HTTP URLs only |
| Frozen-fixture/v1 diff and staged/unstaged whitespace checks | Passed; permanent fixtures and v1 implementation unchanged |

Environment remains Go 1.26.2 darwin/arm64 and Python 3.14.5. The secret scan is
limited to known patterns, not exhaustive detection. No history scan, remote
refresh or unavailable C/kernel/QEMU test is claimed for this section.
These passing reader checks do not complete Phase 1A. Durable segments/rotation,
blob publication, synchronized append/recovery with I/O fault tests, signed
checkpoints and durable signed-state index publication remain unfinished.
No later phase, push, tag, release or deployment. Keep the checkpoint local.

## Missed-gate follow-through — 2026-11-06

The calendar window is Phase 1B, but its complete-and-pushed Phase 1A prerequisite
is absent. Work therefore remains in Phase 1A. Re-read all required project docs
and relevant event/storage/durability/sealing/transport ADRs. No applicable
AGENTS.md, submodule, supplied SBUnix source/revision, target C toolchain or QEMU
build/test support was found in the checkout or adjacent source/build inventory.
The host's installed tools are not a substitute for genuine target acceptance.

Added the proposed [v2 checkpoint contract](v2-checkpoint-contract.md) and corrected
ADR 0007's contradictory publish-then-sign ordering. Covered history must be
synchronized before signing; the complete signed envelope must be synchronized
and atomically published before directory sync and acknowledgement. The contract
defines logical signed scope, exact segment-local prefix boundaries, immutable
count-based identity, lost-response retries, uncertain publication, preservation
of complete valid suffixes and the need for a separately trusted receipt to detect
rollback. A failure-boundary matrix records the future fault-test obligations.
Storage and recovery specifications now link to the same contract.

This is a documentation-only section. No runtime code, permanent fixture or frozen
format changed, and no implementation tests were added for unimplemented behavior.
Exact canonical checkpoint/envelope/blob-set bytes, independent fixture acceptance,
publisher, expected-key reader, recovery and fault tests remain unfinished.
Existing filesystem APIs still reject every signed-state marker. ADR 0007 remains
proposed; the source/toolchain writer gate is unchanged.

| Command/check | Result |
|---|---|
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed formatting, all 9 Go packages, race detection, vet and 6 Python/vector tests; 8 Go packages reused cached results, `verifyv2` executed in both normal/race runs |
| Local Markdown target existence audit | Passed; 13 unique targets, rechecked after documentation edits |
| Limited worktree known-secret-pattern audit | No findings in 106 tracked/nonignored files; private-key headers, AWS access IDs, GitHub/OpenAI token shapes and credential-bearing HTTP URLs only |
| `git diff --exit-code HEAD -- testdata internal scripts Makefile go.mod` | Passed; all runtime code, test code, fixtures and build/dependency files unchanged |
| `git diff --check`; staged whitespace check | Passed |

Environment: Go 1.26.2 darwin/arm64, Python 3.14.5. No changed Go package exists,
so changed-package coverage is not applicable. No mutation fuzzing, history secret
scan, fresh remote-divergence check or unavailable C/kernel/QEMU check was claimed
for this documentation section. These checks do not complete the milestone gate.

**Phase 1A remains blocked and incomplete.** Supplied SBUnix source/revision and
target tooling are required for independent C acceptance before the v2 writer.
Durable segments/rotation, safe blob publication, synchronized append/recovery and
I/O fault tests, signed checkpoints and durable signed-state index publication
remain unimplemented. Keep this checkpoint local. Revised gate dates are needed;
no alternate-date push or Phase 1B/later work is authorized. No push, tag, release
or deployment was attempted.

## Schedule revision — 2026-10-30

After implementation checkpoint `31c69d0`, the owner requested completion by
December. The updated target is December 31, 2026. All eight phase windows and
push dates have been moved into 2026, retaining the daily 09:00 America/New_York
run time and ending recurrence after December 31. The existing automation was
updated in place; model, reasoning effort, project, execution environment and
active status were preserved and read back for verification.

No phase is newly complete and no push was made. Earlier phases must still be
complete and pushed before later work begins; all source/toolchain requirements,
frozen formats, validation gates and scope remain in force. Missing SBUnix source
and tooling remain a blocker. If any gate is missed, keep commits local and work
only within the earliest incomplete phase; report the blocker and need to replan
instead of pushing on another date or skipping ahead. Historical execution
evidence below retains the dates and authorization in effect when recorded.

This schedule-only revision was checked for contiguous date windows ending
December 31, automation/roadmap agreement, local documentation links and whitespace.
Runtime code and fixtures were unchanged; the passing implementation checks below
were not rerun for this documentation-only change.

## Implemented runtime v1

- Strict version-one events, canonical bytes, permanent Go/Python vectors and
  domain-separated SHA-256 links.
- An append-only file-backed recorder with synchronized content-addressed blobs,
  full open-run verification, conservative crash-tail recovery, idempotent event
  retries and a disposable rebuildable index.
- Frozen version-one manifest bytes and three permanent boundary fixtures.
  Canonical signed fields cover run/schema, count, first and terminal hashes,
  referenced-payload-set digest, completion status, recorder seal time, expected-key
  fingerprint and signature algorithm. JSON presentation is outside the signature.
- Explicit standard-library Ed25519 key generation, synchronized atomic key-pair
  publication, restrictive private-key modes and rejection of partial key state.
- Atomic sealing under the append lock; equal retries return a verified existing
  seal, conflicting status fails, and any manifest blocks append/open-run recovery.
- Expected-key sealed verification of signature, complete chain, payloads, signed
  anchors and payload set; authenticated sealed-index rebuilds.

V1 code and all existing permanent event/manifest fixtures remain unchanged.

## Implemented v2 foundation

- Separate event structure, bounded validation, canonical encoding and decoding,
  domain-separated hash, field-sensitivity tests and three permanent Go/Python
  vectors. This does not constitute SBUnix ABI/toolchain acceptance.
- Segment header and record codec with run binding, CRC32C, canonical decode,
  event hashes, recorder/source ordering, duplicate IDs, predecessor links,
  byte/record limits and truncated-versus-corrupt classification.
- Three new permanent independent segment fixtures: an empty run, linked segments
  with interleaved sources and backward parents, and a standalone segment at
  counter/time/ID boundaries. They were constructed in Python without invoking Go.
  Both languages reproduce exact header/segment bytes, hashes, offsets and lengths;
  tests never regenerate expected values. Python also checks a CRC32C known answer.
- `segment.VerifyRun` checks supplied ordered images against an expected run ID,
  starting at segment/recorder sequence 1 and zero predecessor. It maintains global
  event-ID uniqueness, backward parent existence and source continuity across
  segments. Each (source enum, source-instance ID) begins at 1 for a complete run.
- Empty runs have one header-only segment. Only a final segment may be empty.
  Incomplete nonterminal segments are corruption; incomplete final segments return
  `ErrTruncated`; complete invalid records return `ErrCorrupt`. Errors return no
  partial result. Verification never changes or repairs input images.

The frame layer remains read-only and independent of filesystem storage. The new
`verifyv2.Verify` reader discovers canonical positive numbered segment files in a
configured run directory, applies complete-run verification and checks referenced
blob sizes and SHA-256. Shared blobs are checked once; conflicting sizes fail.
Present empty payloads require a zero-byte blob. The disposable index and orphan
blobs are ignored. Filesystem access uses `os.Root`; static symlinks and nonregular
authoritative objects are rejected. Reads have per-segment/per-blob bounds, but the
whole run remains in memory.

Mixed v1 layouts, alternate filenames, gaps, header disagreement and unknown
top-level entries fail closed. Any manifest/checkpoints entry is unsupported until
expected-key v2 verification exists. The reader returns no partial report on error
and never repairs incomplete or corrupt input. It requires a quiescent tree under
exclusive writer ownership and supplies no snapshot or concurrent-host defense.
Neither layer authenticates signatures or establishes durability. A valid open-run
prefix passes without an external terminal anchor; suffix deletion is undetectable.

`verifyv2.BuildIndex` now derives schema-v2 event locations from that complete
verification, in recorder sequence order. Each entry carries event ID/hash,
segment number and segment-local full-frame offset/length. Empty runs use an empty
entries array and zero count/hash; header-only final segments add no entries.
The map-free structure serializes deterministically with Go `encoding/json`.
Missing, malformed, forged, stale or symlinked caches have no influence. Any
verification error returns a zero index, never partially usable locations.
It writes nothing and does not authenticate open state, supply a snapshot, publish
a durable cache or rebuild signed state. V1 code and permanent fixtures are unchanged.

## Phase 1A gate assessment and checkpoint — 2026-11-05

**Gate blocked: Phase 1A is incomplete and must remain local.** Actual supplied
SBUnix source/revision and target tooling are absent. Independent C fixture
acceptance on that tooling remains a prerequisite for the v2 segment writer;
host C or a simulated kernel is not a substitute. Durable numbered segments and
rotation, safe blob publication, synchronized append/recovery with partial-write,
sync-failure and response-loss tests, signed checkpoints and durable index
publication/signed-state rebuilds are still unimplemented. Passing reader tests
cannot satisfy those requirements. Revised gate dates are needed. No later phase,
push, release, tag or deployment is authorized by this blocked assessment.

Read all required project documents and relevant event/storage/durability/sealing/
transport ADRs. No applicable AGENTS.md or supplied SBUnix source/tooling was found
in the checkout. Environment: Go 1.26.2 darwin/arm64, Python 3.14.5. Work date is
November 5 in America/New_York (UTC-05:00); normal Git dates are used.

Added `TestReaderSegmentLimits` with generated valid stress images at exactly
16 MiB and 10,000 records. Strict filesystem verification, index derivation and
tail inspection agree on counts, terminal hashes and all segment-local locations.
A correctly linked next segment continues recorder/source sequences and resets
index offsets locally. Removing the last CRC byte returns strict truncation while
inspection retains the preceding complete records. Complete valid over-limit data
and extra incomplete bytes both fail with zero results in byte-image and filesystem
APIs. Success/failure snapshots check unchanged filesystem state. Generated stress
images supplement the permanent independent fixtures; they are not C acceptance,
writer rotation, recovery, fault injection or durability evidence.

| Command/check | Result |
|---|---|
| `gofmt -w internal/verifyv2/limits_test.go`; `GOCACHE=/tmp/aegis-go-build-cache make fmt-check vet vectors` | Passed formatting, vet and all 6 independent Python/vector tests |
| `GOCACHE=/tmp/aegis-go-build-cache go test -count=1 -timeout=2m -run TestReaderSegmentLimits -v ./internal/verifyv2` | Passed both exact limits and all four over-limit complete/incomplete subcases |
| `GOCACHE=/tmp/aegis-go-build-cache go test -count=1 -timeout=2m -coverprofile=/tmp/aegis-phase1a-gate-coverage.out ./...` | All 9 packages passed uncached; changed-package `verifyv2` statement coverage 91.8% |
| `GOCACHE=/tmp/aegis-go-build-cache go test -count=1 -race -timeout=2m ./...` | All 9 packages passed uncached with race detection, including filesystem integration and v1 I/O fault tests |
| `go tool cover -func=/tmp/aegis-phase1a-gate-coverage.out` with that cache | `Verify`, `verifyReport`, `BuildIndex`, filesystem `InspectTail`, byte-image `VerifyRun`/`InspectTail` 100.0% |
| `GOCACHE=/tmp/aegis-go-build-cache make fuzz-v2 FUZZTIME=10s` | All four targets passed with two workers; 2,667,060 reported executions, no failing corpus |
| Worktree/reachable-history secret-pattern audit | No findings in 105 tracked/nonignored files and 200 unique reachable historical blobs across 14 commits before this checkpoint; scope below |
| Local Markdown target existence audit | Passed; 12 unique local targets, rechecked after documentation edits |
| `git diff --exit-code HEAD -- testdata internal/store internal/event internal/canonical internal/manifest internal/hashchain internal/verify` | Passed; permanent fixtures and v1 implementation unchanged |
| `git fetch origin`; `git rev-list --left-right --count main...origin/main` | Fetch succeeded after sandbox DNS restriction; 10 ahead, 0 behind before this local checkpoint |
| `git diff --check` | Passed; staged diff rechecked before commit |

Fuzz counts: canonical 827,191; header 749,476; record 617,423; run/tail 472,970.
These are bounded regression observations, not exhaustive proof or benchmarks.
Secret scans inspect private-key headers, AWS access IDs, GitHub/OpenAI token
shapes and credential-bearing HTTP URLs without printing matched bytes; they are
limited known-pattern scans, not an exhaustive credential detector. Historical
scan covers every unique blob reachable from all current refs. No new dependency
or production Go change was introduced. A genuine C/QEMU/kernel end-to-end path
cannot run without the missing source/support; v2 writer/recovery/checkpoint
integration tests cannot pass until those implementations exist. The milestone
gate therefore remains incomplete despite all executable checks above passing.

## Checkpoint checks executed on 2026-11-04

Current work date is November 4 in America/New_York (UTC-05:00). Environment remains
Go 1.26.2 darwin/arm64 and Python 3.14.5. Read all required project documents and
relevant event/storage/durability/sealing/transport ADRs. No applicable AGENTS.md or
actual supplied SBUnix source/revision/target tooling was found. Independent C
acceptance on the genuine SBUnix toolchain still blocks the v2 writer.

Added four native fuzz targets: `FuzzDecodeCanonical`, `FuzzDecodeHeader`,
`FuzzDecodeRecord` and `FuzzVerifyRunTail`. They seed directly from permanent
independent bytes and include truncated/trailing frame inputs and complete,
header-only and incomplete final run segments. The record target checks raw bytes
and a separate CRC32C-refreshed candidate to reach canonical parsing/hash checks.
Properties require exact accepted-byte re-encoding, bounded consumed lengths,
unchanged inputs, classified zero-result errors, run/tail agreement and strict
verification plus exact reconstruction of each retained prefix/location.
`make fuzz-v2` defaults to 10 seconds per target and two workers; ordinary Go tests
and race checks always execute its fixture seeds. See [storage format](storage-format.md).

| Command/check | Result |
|---|---|
| `gofmt -w internal/eventv2/fuzz_test.go internal/segment/fuzz_test.go` | Completed; full formatting check passed |
| `GOCACHE=/tmp/aegis-go-build-cache go test -count=1 -timeout=30s -coverprofile=/tmp/aegis-phase1a-fuzz-coverage.out ./internal/eventv2 ./internal/segment` | Passed; package statement coverage 83.7% and 93.6%, respectively; seed/unit coverage excludes mutation execution |
| `go tool cover -func=/tmp/aegis-phase1a-fuzz-coverage.out` with that cache | `VerifyRun` and `InspectTail` 100.0%; `DecodeRecord` 95.5%, `DecodeHeader` 86.8%, `DecodeCanonical` 68.6% |
| `GOCACHE=/tmp/aegis-go-build-cache make fuzz-v2 FUZZTIME=15s` | All four targets passed; two workers each; 4,306,535 reported executions, no failing corpus |
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed all 9 Go packages, race detection, vet, formatting and 6 Python vector tests; unchanged packages reused cached results |
| Local Markdown target existence check | Passed; 12 unique local targets across repository Markdown files |
| Worktree known-secret-pattern scan | No findings in 104 tracked/nonignored files; limited private-key, AWS, GitHub and OpenAI token patterns |
| `git diff --exit-code HEAD -- testdata internal/store internal/event internal/canonical internal/manifest internal/hashchain internal/verify` | Passed; frozen fixtures and v1 implementation unchanged |
| `git diff --check` | Passed; staged diff rechecked before commit |

The mutation execution counts were 1,116,542 (canonical), 1,157,784 (header),
1,097,553 (record) and 934,656 (run/tail). These are bounded regression observations,
not exhaustive proof or a throughput benchmark. No defect was found in this run;
production Go code and all permanent fixtures are unchanged. No new dependency,
filesystem writer, repair or kernel implementation was introduced.

These are section checks, not the complete Phase 1A gate. Actual SBUnix source,
revision and tooling remain absent, blocking independent C acceptance and the
writer. Durable numbered segments/rotation, safe blob publication, synchronized
append/recovery and partial-write/sync/response-loss tests, signed checkpoints,
durable index publication and the full milestone gate remain unfinished. No
genuine kernel/QEMU path is applicable without that source/support. History secret
scanning and fresh remote-divergence checks remain final-gate work. No later phase,
push, tag, release or deployment. Push only November 5 if the entire milestone
passes; a missed gate needs revised dates and permits no alternate-date push.

## Checkpoint checks executed on 2026-11-03

Current work date is November 3 in America/New_York (UTC-05:00). Environment remains
Go 1.26.2 darwin/arm64 and Python 3.14.5. No applicable AGENTS.md or actual supplied
SBUnix source/revision/target tooling was found. Independent C acceptance on the
verified SBUnix toolchain still blocks the v2 writer; no later phase began.

`verifyv2.InspectTail` now performs read-only filesystem discovery and retained-run
verification, then checks every blob referenced by a complete retained record.
It reports the final segment number, retained segment-local byte boundary,
incomplete byte count, and verified retained report. The existing strict `Verify`
and `BuildIndex` still reject final truncation. Shared discovery/blob helpers keep
layout, signed-state, symlink and special-file rejection consistent across APIs.
No file is created, repaired, truncated, replaced or synchronized.

| Command/check | Result |
|---|---|
| `gofmt -w internal/verifyv2/verify.go internal/verifyv2/verify_test.go internal/verifyv2/tail.go internal/verifyv2/tail_test.go` | Completed; full formatting check passed |
| `GOCACHE=/tmp/aegis-go-build-cache go test -count=1 -timeout=30s -coverprofile=/tmp/aegis-phase1a-fstail-coverage.out ./internal/verifyv2` | Passed; changed-package statement coverage 91.8% |
| `go tool cover -func=/tmp/aegis-phase1a-fstail-coverage.out` with that cache | `InspectTail`, `Verify`, `verifyReport` and `BuildIndex` 100.0% |
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed all 9 Go packages, race detection, vet, formatting and 6 Python vector tests; unchanged packages reused cached results |
| Local Markdown target existence check | Passed; 12 unique local targets across repository Markdown files |
| Worktree known-secret-pattern scan | No findings in 102 tracked/nonignored files; limited private-key, AWS, GitHub and OpenAI token patterns |
| `git diff --check` | Passed; staged diff rechecked before commit |

Tests exercise every byte cut in the permanent independent complete-run fixtures
through filesystem reads, comparing pinned boundaries, counts, hashes, logical
events, offsets and lengths. Complete inspection agrees with strict verification.
A blob reference becomes authoritative only when its entire valid record exists;
missing/replaced retained blobs fail even beside an incomplete next record. Tests
also cover forged caches, earlier CRC/boundary/truncation faults, signed markers
beside partial records, missing runs and unchanged filesystem snapshots. Existing
layout, blob, symlink and Darwin FIFO failure tests now also exercise inspection.
A valid deleted suffix remains undetectable without a trusted external anchor.

These are section checks, not the complete Phase 1A gate. The inspection requires
a quiescent, exclusively owned directory, holds the run in memory and supplies no
snapshot, authenticated checkpoint bounds or proof of a crash. Durable segments/
rotation, safe blob publication, synchronized append/recovery and I/O fault tests,
signed checkpoints and durable index publication remain incomplete. No applicable
kernel/QEMU path exists without genuine SBUnix source/support. History secret
scanning and fresh remote-divergence checks remain final-gate work. V1 code and all
permanent fixtures are unchanged. No push, tag, release or deployment; push only on
November 5 if the entire milestone gate passes. A missed gate needs revised dates.

## Checkpoint checks executed on 2026-11-02

Current work date is November 2 in America/New_York (UTC-05:00). Environment remains
Go 1.26.2 darwin/arm64 and Python 3.14.5. No applicable AGENTS.md or actual supplied
SBUnix source/revision/target tooling was found. The independent Go/C/Python
writer-acceptance gate remains blocked; no v2 writer or later phase began.

`segment.InspectTail` reports a retained segment-local boundary and incomplete
final-record byte count, with complete-run verification of the retained prefix.
Complete runs return zero incomplete bytes. Partial final headers, complete corrupt
records, nonterminal truncation, exceeded limits and invalid retained history
return an error with no partial result. Images and their slice headers are unchanged.
See [crash recovery](crash-recovery.md) for the contract. This is read-only inspection,
not filesystem recovery or permission to truncate checkpoint-covered state.

| Command/check | Result |
|---|---|
| `gofmt -w internal/segment/tail.go internal/segment/tail_test.go` | Completed; full formatting check passed |
| `GOCACHE=/tmp/aegis-go-build-cache go test -count=1 -timeout=30s -coverprofile=/tmp/aegis-phase1a-tail-coverage.out ./internal/segment` | Passed; changed-package statement coverage 93.6% |
| `go tool cover -func=/tmp/aegis-phase1a-tail-coverage.out` with that cache | `InspectTail` and `VerifyRun` 100.0% |
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed all 9 Go packages, race detection, vet, formatting and 6 Python vector tests; unchanged packages reused cached results |
| Local Markdown target existence check | Passed; 12 unique local targets across repository Markdown files |
| Worktree known-secret-pattern scan | No findings in 100 tracked/nonignored files; limited private-key, AWS, GitHub and OpenAI token patterns |
| `git diff --check` | Passed; staged diff rechecked before commit |

Tests check every byte cut in both permanent complete-run fixtures against their
independent header/record offsets, hashes and logical events. They cover empty
runs/final segments, incomplete headers, complete CRC and length corruption,
nonterminal truncation, cross-segment source/parent/ID/link failures before a
partial suffix, complete invalid final-record semantics, wrong run binding,
missing/oversized segments, unchanged input images and the exact 10,000-record
boundary plus a forbidden extra fragment. Valid suffix deletion still succeeds
without an external anchor, explicitly retaining the known trust limitation.

These are section checks, not the complete milestone gate. The inspector does not
check blobs, filesystem state or signed checkpoint bounds, and performs no repair
or synchronization. Durable segments/rotation, safe blob publication, append and
recovery I/O fault tests, signed checkpoints and durable index publication remain
incomplete. No QEMU/kernel path is applicable without genuine SBUnix source and
support. History secret scanning and fresh remote-divergence checks remain final
gate work. V1 code and every permanent fixture remain unchanged. No push, tag,
release or deployment; November 5 remains the sole possible Phase 1A push date,
contingent on the full gate passing.

## Checkpoint checks executed on 2026-11-01

Current work date is November 1 in America/New_York (UTC-05:00). Environment remains
Go 1.26.2 darwin/arm64 and Python 3.14.5. Go checks use
`GOCACHE=/tmp/aegis-go-build-cache`. No project AGENTS.md, supplied SBUnix source,
revision or target-toolchain support was found. The independent Go/C/Python writer
acceptance prerequisite is still blocked; no v2 writer or later-phase work began.

| Command/check | Result |
|---|---|
| `gofmt -w internal/verifyv2/index.go internal/verifyv2/index_test.go internal/verifyv2/verify_test.go` | Completed; full formatting check passed |
| `go test -timeout=30s -coverprofile=/tmp/aegis-phase1a-indexv2-coverage.out ./internal/verifyv2` with the cache above | Passed; changed-package statement coverage 90.4% |
| `go tool cover -func=/tmp/aegis-phase1a-indexv2-coverage.out` | `BuildIndex` 100.0%; `Verify` 96.2%; filename parser 100.0% |
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed formatting, all 9 Go packages, race detection, vet and all 6 Python vector tests; unchanged Go packages reused cached results |
| Local Markdown target existence check | Passed; 16 targets checked and rechecked before commit |
| Worktree known-secret-pattern scan | No findings in 98 tracked/nonignored files; covers known private-key, GitHub, AWS and OpenAI token patterns only |
| `git diff --check` | Passed; staged diff rechecked before commit |

Tests compare the complete derived index against independent permanent fixture
locations/hashes and decode each indexed byte slice as exactly one framed record.
They check deterministic repeated serialization, empty-run representation,
header-only final segments, cache loss/forgery/malformed bytes/directories/symlinks,
caller mutation independence and unchanged filesystem contents/modes/names.
Existing filesystem adversarial tests now also require a zero index and matching
error for malformed layouts, corruption, truncation, wrong run binding, missing or
changed blobs, conflicting blob sizes, static symlinks and unsupported signed state.
A valid cached index cannot hide a replaced blob. A valid suffix deletion still
passes with a shorter rebuilt index, explicitly demonstrating the external-anchor
requirement rather than treating the old cache as authoritative.

These are section checks, not the complete Phase 1A gate. Durable writer/rotation,
blob publication, append/recovery fault handling, signed checkpoints and durable
index publication remain incomplete. No applicable QEMU/kernel/end-to-end path
exists without supplied SBUnix source/support. History secret scanning and fresh
remote-divergence checks remain final-gate work. No push, tag, release or deployment.

## Checkpoint checks executed on 2026-10-30

Environment remains Go 1.26.2 darwin/arm64 and Python 3.14.5. `CODEX_HOME` is not
set in the shell; the automation memory was read from its configured absolute path.
Go checks use `GOCACHE=/tmp/aegis-go-build-cache`.

| Command/check | Result |
|---|---|
| `gofmt -w internal/verifyv2` | Completed; full formatting check passed |
| `go test -timeout=30s -coverprofile=/tmp/aegis-phase1a-verifyv2-coverage.out ./internal/verifyv2` with the cache above | Passed focused filesystem/blob and permanent-fixture tests; statement coverage 89.8% |
| `go tool cover -func=/tmp/aegis-phase1a-verifyv2-coverage.out` | `Verify` 96.2%; canonical filename parser 100.0% |
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed formatting, all 9 Go packages, race detection, vet and all Python checks; unchanged packages reused cached Go results |
| Python unittest discovery through `make check` | 6 tests passed; all permanent event-v1/event-v2/manifest/segment vectors unchanged |
| Local Markdown target existence check | Passed; 13 links checked before this ledger edit and rechecked before commit |
| Worktree known-secret-pattern scan | No findings in 96 tracked/nonignored files; checks known private-key, GitHub, AWS and OpenAI token patterns only |
| `git diff --check` | Passed before ledger edit; staged diff rechecked before commit |

Tests cover both permanent complete-run fixtures on disk, shared/empty blobs,
missing/replaced/short/long blobs, conflicting size references, missing blob trees,
canonical filename boundaries through u32 maximum, gaps, mixed formats,
filename/header disagreement, oversized segments, wrong expected run IDs, missing
runs, static internal/external symlinks at each authoritative path component and
named pipes on Darwin/Linux. Snapshot comparisons check unchanged names, modes,
symlink targets and contents on success/failure. Complete corruption and final
versus nonterminal truncation are classified without repair. Unsupported signed
state is refused even for malformed files, empty directories and dangling links.
Valid suffix deletion still passes without an external anchor, as documented.

These are section checks, not the Phase 1A milestone gate. No QEMU or end-to-end
kernel path is applicable because SBUnix source/support is absent. No writer,
publication, synchronization, recovery or signed-checkpoint behavior was added.
History secret scanning and fresh remote-divergence checks remain final-gate work.

## Checkpoint checks executed on 2026-10-29

Environment: Go 1.26.2 darwin/arm64, Python 3.14.5. Go commands use
`GOCACHE=/tmp/aegis-go-build-cache` because the default cache is outside the sandbox.

| Command/check | Result |
|---|---|
| `gofmt -w internal/segment` | Completed; `make check` formatting check passed |
| `go test ./internal/segment` | Passed focused segment tests |
| `python3 -m unittest discover -s scripts -p 'test_segment_vectors.py' -v` | 2 tests passed |
| `GOCACHE=/tmp/aegis-go-build-cache make check` | Passed formatting, all Go tests, race detection, vet and all Python checks |
| `go test ./...` and `go test -race ./...` through `make check` | All 8 packages passed; unchanged package results reused Go's cache |
| `go vet ./...` through `make check` | Passed without diagnostics |
| Python unittest discovery through `make check` | 6 tests passed; 4 v1 event, 3 v2 event, 3 manifest and 3 segment fixtures checked |
| `go test -coverprofile=/tmp/aegis-phase1a-segment-coverage.out ./internal/segment` | Passed; changed package statement coverage 92.1% |
| `go tool cover -func=/tmp/aegis-phase1a-segment-coverage.out` | New `VerifyRun` function statement coverage 100.0% |
| Local Markdown link-target existence check | Passed; 12 targets checked before this ledger edit, rechecked before commit |
| Worktree known-secret-pattern scan | No findings in 93 tracked/nonignored files before this ledger edit |
| `git diff --check` | Passed before final staging; rechecked before commit |

New tests cover every byte truncation boundary of a two-record segment, source
interleaving and source-identity separation, cross-segment duplicate IDs, missing
and forward parents, source gaps/rollbacks, malformed ordering/run binding,
individually valid disconnected segments, missing/reordered/duplicated segments,
empty nonterminal segments, final corruption/truncation and unchanged input bytes.
They explicitly demonstrate the valid-prefix limitation.

These are section checks, not a completed milestone gate. No applicable QEMU or
end-to-end kernel path exists to execute. The final milestone also requires the
remaining durable storage/checkpoint implementation and its fault/integration
checks, history secret scan, clean worktree, and fresh remote-divergence check.

## Important invariants

1. A v1 event acknowledgement follows synchronized log/blob storage; seal
   acknowledgement follows durable atomic manifest publication and directory sync.
2. A failed append or seal may have committed; identical retries resolve the
   durable result instead of duplicating it. Index failure cannot erase authority.
3. Complete events and referenced blobs are authoritative while open. The expected-key
   signed manifest adds the sealed count/terminal anchor; indexes remain disposable.
4. Trust comes from the expected public key supplied outside a run, never a key
   chosen beside history by an attacker. Invalid existing manifests fail closed.
5. A signature does not prove event truth, recorder honesty, capture completeness,
   trustworthy timestamps or effects outside the instrumented boundary.
6. One process owns a data root; only in-process writer serialization is implemented.
7. Complete invalid records are corruption. Future v2 recovery may discard only an
   incomplete final record in the final open segment, subject to checkpoint bounds.
8. V1 and v2 bytes remain separate versions. No permanent fixture is rewritten.

## Remaining Phase 1A work and blockers

- Durable numbered append-only v2 segments and rotation at the 16 MiB/10,000-record
  limits. Read-only filesystem discovery and run-format separation are implemented.
- Safe v2 content-addressed blob publication and synchronization. Read-only
  referenced-blob verification is implemented.
- Synchronized append and truncated-tail recovery, with partial-write, sync-failure
  and lost-response tests; no repair of complete corrupt records.
- A rebuildable v2 index and synchronized signed incremental checkpoints, including
  expected-key verification and deletion/rollback cases. Read-only in-memory index
  derivation is implemented; durable publication and signed-state rebuilds are not.
- Exact remaining checkpoint/rotation contracts and acceptance evidence. ADR 0007
  remains proposed. Preserve v1 support throughout.
- Independent C acceptance requires verified target build/link support and an
  independent checker. Actual supplied SBUnix source/revision is now inspected;
  ignored userspace/build inputs and a failing prebuilt baseline are documented
  in the source intake. Existing canonical documentation gates merging a v2 segment
  writer on independent Go/C/Python fixture review. Do not bypass that prerequisite.

The next section should resolve remaining format/checkpoint contracts or prepare
further acceptance checks within that gate. Complete reproducible source/build and
independent C acceptance using the supplied revision before kernel work. Phase 1B
must not be simulated or begun before Phase 1A completes and pushes.

## Honest limitations and deferred work

There is no HTTP service, CLI, Python SDK, deterministic invoice demonstration,
replay engine, policy enforcement, kernel integration or UI. Source labels do not
authenticate producers. Kernel process/capability/budget/transport/QEMU behavior
is unverified; source intake and a prebuilt boot do not implement Aegis enforcement.

The v1 store rescans full logs and referenced blobs before append; neither runtime
has measured performance claims. Payloads and local raw private keys are not
encrypted. Cross-process exclusion, key rotation/revocation, hardware-backed keys,
orphan collection, trusted external inventory/anchoring and physical power-loss
validation across filesystems remain unavailable. Whole-run or manifest deletion
requires an external inventory to detect. Key theft permits alternate signatures.

SQLite/dependency policy and license review remain open. UI, WASM and
OpenTelemetry stay deferred. No release, tag or deployment is authorized.

## Reproduction

```sh
export GOCACHE=/tmp/aegis-go-build-cache
make check
go test -count=1 -timeout=30s -coverprofile=/tmp/aegis-phase1a-fstail-coverage.out ./internal/verifyv2
go test -count=1 -timeout=30s -coverprofile=/tmp/aegis-phase1a-tail-coverage.out ./internal/segment
go test -coverprofile=/tmp/aegis-phase1a-segment-coverage.out ./internal/segment
go test -timeout=30s -coverprofile=/tmp/aegis-phase1a-verifyv2-coverage.out ./internal/verifyv2
go test -timeout=30s -coverprofile=/tmp/aegis-phase1a-indexv2-coverage.out ./internal/verifyv2
```

Checks create temporary test keys only; they do not start a service or contact a
model. The checkpoint commit uses the normal current Git author/committer dates.


## Repeatable RV64 compile probes — 2026-11-29

Calendar Phase 3 remains gated by incomplete/unpushed Phase 1A. Started clean at
`7160e79`, twenty-three ahead of cached origin/main; no remote refresh. Concurrent
C run-verifier edits appeared during this run and were preserved, excluded from
this section's checkpoint. Revised gate dates remain required; no later phase or
alternate-date push is permitted.

Added the [compile-only runner](sbunix-compile-probes.md) and seven failure/evidence
tests. It validates the exact bundle bytes extracted, snapshots compiled project
inputs, records commands/tool/input/object identities and diagnostics, checks RV64
ELF headers, rejects existing output and preserves failed evidence. No source/build
script, linker or target binary is executed. The initial strict-C11 ABI probe failed
on GNU syntax in supplied kernel headers; the ABI probe now explicitly uses GNU
C11, while both checker cores retain strict C11/pedantic warnings as errors.

Real Clang 22.1.7 produced all three objects in
`/tmp/aegis-rv64-probes-20261129-final`; evidence identifies the exact concurrent C
input snapshots used. This is compile-only evidence, not acceptance of those
uncommitted edits. The supplied checkout still matches all 323 pinned identities.
No target linker was found in inspected Homebrew LLVM/RISC-V executable locations.
No link, target execution, clean source rebuild or new QEMU observation is claimed.
The failing/incomplete prebuilt baseline and target fixture acceptance stay open.

Section validation: seven new runner tests passed.
`GOCACHE=/tmp/aegis-go-build-cache make check` passed formatting, all nine Go
packages/race, vet and 66 Python tests (Go normal/race results cached).
All 38 local Markdown file targets exist. Limited known-pattern scans found no
secrets in 138 worktree files; this is not exhaustive detection. No Go package
changed for coverage. Frozen formats, v1,
permanent fixtures, source bundle, dependencies and Makefile are unchanged by this
section. Phase 1A writer/rotation/blobs/recovery/I/O faults/signed checkpoints/durable
index remain unfinished. Keep this checkpoint local; no push/tag/release/deployment.
