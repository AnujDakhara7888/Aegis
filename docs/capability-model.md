# Capability and budget model

Status: source-independent design contract. Kernel placement is blocked on the
actual SBUnix source tree.

## Kernel capabilities

A capability is a kernel-managed, process-bound handle. Supplying a trusted-looking
path, destination, or integer does not grant authority. A lookup must validate the
current process, run binding, handle generation, type, state, scope, requested
operation, and any kernel-visible budget.

Each entry contains or references:

- slot and generation, or an equally strong source-supported opaque handle;
- owning process/agent identity and Aegis run ID;
- capability type, resource scope, and allowed operations;
- open, revoked, or closed state;
- optional expiration and kernel budget;
- optional trusted-proxy policy ID.

Capabilities do not transfer automatically. Fork and child-process inheritance
default to none. Any later inheritance rule must be explicit, attenuated, and
recorded. Revocation, close, stale generations, table exhaustion, and use by the
wrong process or run fail closed.

The initial capability set must be derived from verified SBUnix facilities. Likely
candidates are file read/write, directory traversal, host-channel use, child-process
creation, and privileged event-channel access; none is claimed as implemented.

## Enforcement split

The SBUnix kernel may enforce only kernel-visible authority: process identity,
filesystem/process operations, host-channel access, and source-supported resource
budgets. The Go proxy enforces destination/tool/model allowlists, approvals,
expiration, revocation, idempotency, rate limits, tokens, requests, and estimated
cost.

Proxy requests bind run ID, process/agent identity, capability ID, request ID or
nonce, destination/tool, operation, payload digest, applicable budget, and policy
version. The proxy rejects substitution, replay of non-idempotent requests, wrong
run/process use, revoked/expired authority, disallowed destinations, and exhaustion.

## Budgets

Kernel candidates, subject to source inspection:

- CPU ticks charged at scheduler/timer boundaries;
- pages charged before allocation succeeds;
- child-process and open-handle counts checked before creation;
- bytes admitted to the host channel.

Proxy budgets include model requests, input/output tokens, tool calls,
per-destination calls, estimated cost, and approvals.

Every budget has a configured maximum, synchronized current consumption,
overflow-safe arithmetic, defined exhaustion behavior, and a denial, throttling,
or termination event. Observing memory after allocation is not enforcement.
