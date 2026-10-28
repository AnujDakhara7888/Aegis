# ADR 0009: Process-bound kernel capability handles

Status: proposed; exact representation blocked on SBUnix source.

## Decision

Authority is represented by kernel-managed handles bound to an owning process and
Aegis run. A handle lookup validates slot/generation or an equivalent opaque value,
owner, run, type, state, scope, operation, and budget. Integers and destination
strings supplied by userspace are never authority by themselves.

Capabilities do not transfer or survive close/revocation by default. Table
exhaustion and stale-handle use fail closed and emit structured events.

## Consequence

The capability table location and synchronization primitive cannot be chosen until
the process structure, fork behavior, and syscall locking are verified.
