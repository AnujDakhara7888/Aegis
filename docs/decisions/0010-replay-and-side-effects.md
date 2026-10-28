# ADR 0010: Replay, forks, and external side effects

Status: proposed, 2026-10-28.

## Decision

Strict replay returns recorded model/tool results, performs no external effects,
checks each expected call, and stops at first divergence. Forked execution creates
a linked new run and uses sandbox/test adapters unless a fresh capability,
idempotency key, explicit intent, and required approval authorize a live effect.

Irreversible operations use intent, dispatch, result, reconciliation/completion,
and checkpoint events. Unknown dispatch outcomes require status reconciliation or
human intervention and are never blindly retried.

## Consequence

Aegis claims side-effect-safe replay, not deterministic inference or generic
exactly-once execution.
