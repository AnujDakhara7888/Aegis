# Roadmap

| Milestone | Deliverable and acceptance gate |
|---|---|
| 0 Project contract — complete | Scaffold, explicit invariants, byte specifications, threat model, ADRs and task list |
| 1 Recorder core — complete | Validated events, canonical vectors, hash chain, durable log/blob store, rebuildable index, recovery, verifier and fault tests |
| 0B Design correction — active | Preserve v1; specify cross-layer event/storage v2, transport gate, capabilities, replay, proxy, and limitations |
| 1A Segmented recorder v2 | Canonical v2 vectors, binary segments, checksums, blobs, signed checkpoints and rebuildable index |
| 1B Thin AgentOS — go/no-go | Inspect supplied SBUnix source, enforce one real denial, export it, record it and test the full QEMU path |
| 2 Replay/recovery | Strict side-effect-free replay, checkpoints/resume, crash reconciliation, forks, substitutions and first divergence |
| 3 Capability/proxy | Capability lifecycle, trusted proxy, destination/tool restrictions, expiry, revocation, idempotency and approvals |
| 4 Resource budgets | Source-supported kernel budgets and proxy request/token/tool/cost budgets with boundary/concurrency tests |
| 5 Candidate-policy evaluation | Training/held-out/adversarial corpora, candidate synthesis and counterfactual regression reports |
| 6 Optional transparency | Merkle proofs, signed tree heads, persistent monitors and gossip only after prior gates pass |
| 7 Publication | Reproducible evaluation, adversarial demos, exact limitations and measured claims only |

Do not start the HTTP service, replay, proxy, policy, UI, or transparency milestones
around an unverified kernel assumption. Phase 1B is the first project-level
go/no-go gate after the minimal v2 recorder path exists.
No kernel work without actual source. The progressive-build automation authorizes
normal pushes to `origin/main` only at completed date-specific milestone gates:
the schedule below, revised by the owner on 2026-10-30 to target completion by
December 31, 2026. It supersedes the original November 8 through February 28 dates
in historical checkpoint notes. Daily automation runs remain at 09:00
America/New_York and end after December 31.

| Phase | Work window (2026) | Push gate, only if complete |
|---|---|---|
| 1A Segmented recorder v2 | October 29–November 5 | November 5 |
| 1B Genuine SBUnix kernel slice | November 6–13 | November 13 |
| 2 Replay and recovery | November 14–24 | November 24 |
| 3 Capabilities and trusted proxy | November 25–December 4 | December 4 |
| 4 Resource budgets | December 5–11 | December 11 |
| 5 Candidate-policy evaluation | December 12–18 | December 18 |
| 6 Optional transparency extension | December 19–23 | December 23 |
| 7 Hardening and publication preparation | December 24–31 | December 31 |

Earlier phases must be complete and pushed before later work begins. These are
targets, not acceptance evidence or permission to bypass source/toolchain gates,
tests or scope. A missed gate permits only safe work in the earliest incomplete
phase with local commits; report the blocker and request revised gate dates. Do
not push on an alternate date or skip ahead to catch up. After December 31, make
no further project changes or pushes under this schedule; report unfinished work
for replanning. Intermediate passing sections may be committed locally on their
real work date. No tags, releases or deployments are authorized. Initial components
use standard libraries and local simulated services; the kernel slice requires
genuine supplied SBUnix source and support.

Future replay defaults: pure operations may reexecute; reads and model calls use
recorded results; reversible writes simulate; irreversible writes never repeat
automatically. Approvals are branch-scoped. A live writing fork requires explicit
intent, fresh idempotency key, valid capability, required approval and new lineage.

## Phase 1A gate status — 2026-11-05

The November 5 gate is blocked and incomplete. Supplied SBUnix source/revision and
target tooling are absent, preventing independent C acceptance required before
the v2 writer. Durable segmented writing/rotation, blob publication, synchronized
recovery and I/O fault tests, signed checkpoints and durable index publication
are unfinished. Reader acceptance checks pass but do not complete this gate.
Keep checkpoints local, do not begin Phase 1B, and obtain revised gate dates.
No alternate-date push is permitted by the current schedule. Exact evidence is
recorded in [project state](project-state.md).

## Source intake — 2026-11-13

The owner supplied SBUnix at `8aed0eb`; the [source audit](sbunix-source-audit.md)
records actual ABI/process/syscall/device/test paths, ignored userspace inputs,
compile-only RV64 checks and a failing prebuilt baseline (98/99 user programs).
Source availability is resolved, but reproducible target build/link support,
independent C fixture acceptance and Phase 1A durability work remain incomplete.
Phase 1B cannot begin or pass its November 13 gate. Revised gate dates are needed;
no alternate-date push or later-phase catch-up is authorized.
