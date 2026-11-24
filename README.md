# Aegis

Cross-layer record and replay for untrusted AI agents.

An agent incident can span a retrieved document, a model decision, a tool request,
and an operating-system operation. Aegis aims to connect that causal history to
capability enforcement and safe replay. The eventual local invoice demonstration
will use deterministic mock models and simulated payments, without paid APIs.

**Current stage:** runtime v1 signed sealing is complete; cross-layer Phase 0B
design correction is active. This is a tested local storage library with
authenticated sealed-run verification, not an operational service or a complete
security boundary yet. See
[project state](docs/project-state.md) for executed checks and
[tasks](docs/tasks.md) for acceptance criteria.

The current slice defines validated events, a byte-level canonical encoding,
permanent cross-language vectors, SHA-256 chaining, an append-only JSONL store,
content-addressed payloads, full open-run verification, crash-tail recovery,
idempotent retries, a rebuildable derived index, Ed25519 recorder keys, atomic
signed manifests, and expected-key sealed-run verification. HTTP, CLI, SDK,
replay, kernel enforcement, and the UI are future milestones. There is no runnable
invoice demo yet and no performance claim.

The proposed cross-layer event and segmented-storage formats are version two.
Version one remains frozen and readable. The owner supplied SBUnix source on
November 13; see the [source intake](docs/sbunix-source-audit.md) for its revision,
ABI checks, reproduction gaps and failing prebuilt baseline. Kernel implementation
still requires complete/pushed Phase 1A and source/toolchain acceptance; a
host-generated event is never described as kernel enforcement.

The local Phase 1A foundation now includes event v2 validation, canonical encoding,
strict binary decoding, permanent Go/Python vectors, and an in-memory segment-frame
codec with CRC32C and chain checks. No v2 filesystem writer or kernel bridge is
claimed yet.

A read-only v2 filesystem verifier also discovers numbered segments and verifies
referenced blobs without modifying a run or trusting an index. It requires a
quiescent directory and refuses signed state until v2 checkpoint verification is
implemented; open history still needs an external terminal anchor.

## Architecture

Data flow: untrusted agent → trusted recorder/proxy → event log and payload
blobs; AgentOS → privileged audit reader → host adapter → recorder. Causal parent
IDs connect decisions; per-run sequences establish physical order.
See [architecture](docs/architecture.md) and [roadmap](docs/roadmap.md).

## Local verification

Requires Go 1.26 or newer, Python 3.10 or newer, and a host C11 compiler (`cc`,
or set `CC`). The checks use standard libraries without third-party packages.
From the repository root:

```sh
make check
# Optional bounded mutation fuzzing of the proposed v2 readers:
make fuzz-v2 FUZZTIME=15s
# Individual checks:
go test ./...
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p 'test_*.py' -v
```

If the default Go build cache is restricted, prefix `make check` with
`GOCACHE=/tmp/aegis-go-build-cache`.

The four v2 fuzz targets also run their permanent-fixture seeds during ordinary
Go tests. See [storage format](docs/storage-format.md) for their properties and
limits; a bounded fuzz pass does not complete the recorder or kernel gate.

Python checks independent format vectors and the preserved
[SBUnix source bundle](third_party/sbunix-source/README.md); it is not an SDK.
It also compiles and exercises an independent [C event-v2 checker](scripts/c/README.md)
on the host. Host tests and RV64 object compilation do not satisfy target fixture
acceptance; the SBUnix build/link and execution prerequisite remains open.
No network services or credentials are needed.

## Security model

Sealed history is **tamper-evident relative to the expected recorder public key**.
A hash chain alone can be rewritten and recomputed; the signed manifest supplies
the trusted event count, terminal anchor, payload-set digest, and completion state.
Open-run verification still cannot detect deletion of a valid terminal suffix.
Neither signatures nor recording establish that the recorder was honest or that
it captured every action.

The recorder, host, signing key, and eventual trusted proxy/kernel are trusted.
Agent content and tool arguments are untrusted. Compromised hosts, key theft,
and actions outside instrumented boundaries are out of scope. Read the
[threat model](docs/threat-model.md) and [limitations](docs/limitations.md).

This checkout is the runtime repository, using neutral module path
`aegis.local/runtime`. SBUnix remains a separate supplied source checkout.
The initial license is [MIT](LICENSE), subject to review before publication.
