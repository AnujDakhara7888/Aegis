# Replay and side-effect semantics

Status: design contract; implementation has not started.

## Strict replay

Strict replay reconstructs runtime state from verified events and checkpoints. It
returns recorded model and tool results, verifies that each replayed request matches
the recorded call type, order, version, and payload digest, and stops at the first
divergence. It never contacts an external model, tool, payment service, message
service, or other side-effecting destination.

Strict replay does not claim deterministic model inference. It reproduces the
recorded result and checks the execution around that result.

## Forked execution

A fork creates a new run with a parent-run ID and fork-event or checkpoint
reference. It may substitute an explicitly selected prompt, model result, tool
result, policy, or configuration and then execute subsequent runtime logic.

External writes use sandbox or test adapters by default. A live irreversible
operation requires explicit intent, a fresh idempotency key, a valid capability,
any required approval, and a new recorded lineage. A fork never inherits permission
to repeat an earlier irreversible effect merely because the parent performed it.

## Divergence

The engine reports the first changed observable event. Divergence classes include:

- additional, missing, reordered, or changed call;
- changed request payload, model/tool version, or recorded result;
- changed state transition, capability decision, side-effect intent, or termination;
- invalid checkpoint, parent link, or expected event hash.

Reports identify field names and digests without exposing secret payloads by
default.

## Side-effect lifecycle

Every potentially irreversible operation has a stable operation ID and these
recorded stages:

1. intent persisted;
2. dispatch attempted;
3. result or unknown outcome recorded;
4. reconciliation or completion recorded;
5. checkpoint includes the resolved state.

Idempotency and provider reconciliation may produce an effectively-once economic
outcome for a specific adapter. Aegis does not claim generic exactly-once execution.

| Crash point | Required behavior |
|---|---|
| Before intent persistence | No operation is authorized or recoverable |
| After intent, before dispatch | Safe to resume from recorded intent after policy checks |
| After dispatch, before result | Reconcile by operation/idempotency ID; never blindly repeat |
| After result, before completion | Persist completion from the recorded result |
| After completion, before checkpoint | Rebuild checkpoint from authoritative events |
| After checkpoint | Resume only after checkpoint verification |
