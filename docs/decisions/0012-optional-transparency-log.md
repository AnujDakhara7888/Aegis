# ADR 0012: Optional transparency extension

Status: deferred, 2026-10-28.

## Decision

Keep the per-run hash chain. Consider a Merkle transparency layer only after the
kernel slice, segmented recorder, strict replay, crash recovery, capability/proxy
enforcement, and budgets pass their acceptance gates.

Any extension must domain-separate leaf and internal-node hashes, produce inclusion
and append-only consistency proofs, sign tree heads, persist monitor checkpoints,
and demonstrate conflicting-root detection. A development witness uses a separate
process and key; meaningful full-host resistance requires another machine,
administrative domain, or external anchor.

## Consequence

Proofs establish inclusion or observed append-only extension under stated key and
witness assumptions. They do not prove event truth, completeness, or resistance to
collusion between every recorder and witness.
