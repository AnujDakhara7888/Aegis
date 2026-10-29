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
Phase 1A on 2026-11-08, Phase 1B on 2026-11-23, Phase 2 on 2026-12-14, Phase 3
on 2027-01-04, Phase 4 on 2027-01-18, Phase 5 on 2027-02-01, Phase 6 on
2027-02-15, and Phase 7 on 2027-02-28. Earlier phases must be complete and pushed
before later work begins. Intermediate passing sections may be committed locally
on their real work date. No tags, releases or deployments are authorized. Initial
components use standard libraries and local simulated services.

Future replay defaults: pure operations may reexecute; reads and model calls use
recorded results; reversible writes simulate; irreversible writes never repeat
automatically. Approvals are branch-scoped. A live writing fork requires explicit
intent, fresh idempotency key, valid capability, required approval and new lineage.
