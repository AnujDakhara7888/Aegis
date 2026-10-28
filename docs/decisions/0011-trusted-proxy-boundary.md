# ADR 0011: Trusted host proxy boundary

Status: proposed, 2026-10-28.

## Decision

SBUnix will not contain TCP/IP, HTTP, model-provider, tool-provider, or payment
logic. A verified kernel-host channel reaches a trusted Go proxy. The kernel gates
channel access and kernel-visible resources; the proxy gates destinations, tools,
models, approvals, rate limits, tokens, requests, and estimated cost.

Every request binds run, process/agent, capability, nonce/request ID, destination,
operation, payload digest, policy version, and applicable budget. The proxy fails
closed on substitution, replay, wrong-owner use, revocation, expiry, disallowed
scope, and exhaustion.

## Consequence

Kernel and proxy decisions are separately recorded and causally correlated. The
kernel never claims to understand token or monetary units.
