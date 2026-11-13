# Threat model

The sealed recorder detects changes to a completed run made by someone lacking
the expected recorder private key. The expected public key must
come from a separately trusted configuration, never from the run being verified.

Untrusted: agent process, prompts/documents, generated content/arguments, external
responses, user tool code, and future WASM modules. Trusted: recorder and storage,
verification implementation, signing key, host OS, eventual proxy, AgentOS kernel,
and privileged audit reader. Labels such as KERNEL do not authenticate a client;
the future bridge must authenticate and preserve causal correlation explicitly.

Excluded: compromised recorder/OS, signing-key theft, recorder omissions, an
attacker able to rewrite history and access the key, physical attacks, full host
compromise, and effects outside instrumented boundaries. Local bearer auth does
not defend against a compromised local account. Payloads may contain secrets;
content addressing is not encryption or redaction. Raw payloads are never returned
by default in the planned API; storage permissions still matter.

Precise current claim: sealed runs are tamper-evident relative to the expected
recorder public key. Open-run hashes remain unauthenticated: an attacker may
recompute a whole chain or remove its tail. No protected execution, honest-recorder,
or completeness claim is made.

## Cross-layer scope for the next architecture

In scope after the kernel slice exists: unauthorized filesystem or host-channel
operations, forged or cross-process capability handles, revoked/closed handles,
resource exhaustion, duplicate delivery, interrupted execution, recorder crash,
truncated/corrupt records, post-hoc modification without the expected signing key,
tool timeout/malformed results, changed model or tool behavior, and candidate-policy
regressions.

Out of scope unless separately implemented: compromised SBUnix or host kernels,
host root controlling recorder and witnesses, stolen signing keys, hardware side
channels, complete prompt-injection prevention, semantic correctness of model
output, all covert channels, Byzantine consensus, and perfect reproduction of
nondeterministic services.

Record checksums detect torn or accidentally corrupt frames. Hash links detect
changes relative to an anchored terminal state. Signatures authenticate covered
state relative to an expected key. None proves event truth, observation completeness,
or recorder/kernel honesty.

The read-only v2 filesystem verifier rejects static symlink substitutions and
nonregular authoritative files, bounds segment/blob reads, checks canonical file
numbering and referenced blob bytes, and refuses unsupported signed state. The
configured run directory, exclusive writer ownership and quiescent tree are trusted
preconditions. This is not a snapshot or defense against a concurrently hostile
host, mount changes, hard-link mutation or valid terminal-suffix deletion. It does
not make open history authenticated or demonstrate safe blob publication.

The November 13 [SBUnix source intake](sbunix-source-audit.md) found kernel logs
and userspace console output sharing UART TX, plus single-user UID/GID stubs.
Console framing/checksums therefore cannot authenticate kernel-origin events or
a privileged reader. A future channel must enforce producer access independently;
source inspection and an unverified prebuilt boot do not establish that boundary.

Read-only filesystem tail inspection verifies every complete retained record and
its blobs before reporting an incomplete terminal fragment. The fragment cannot
suppress an earlier failure or signed-state marker. A payload reference inside
incomplete bytes has no authority. Inspection performs no repair and cannot prove
that a crash occurred or authenticate a checkpoint boundary. It retains the same
trusted-directory, quiescent-tree and unauthenticated-suffix limitations above.
