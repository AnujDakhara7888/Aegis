# ADR 0007: Segmented append-only storage version two

Status: proposed, 2026-10-28.

## Context

Storage v1 uses strict JSONL and a replaceable JSON index. Cross-language kernel
ingestion requires canonical binary records, torn-write detection independent of
JSON parsing, segment rotation, and incremental signed checkpoints.

## Decision

Keep storage v1 readable. New v2 runs use numbered `.aegislog` segments with a
versioned run-bound header. Each bounded record contains a length, canonical event
v2 bytes, event hash, and CRC32C checksum. Only an incomplete final record in the
last open segment may be truncated. Complete invalid records fail closed.

Payloads remain content addressed. Checkpoints are written and synchronized to a
temporary file, atomically renamed, followed by directory synchronization, then
signed. Any query index is disposable and rebuildable entirely from segments and
blobs.

## Consequences

The recorder must distinguish accepted, buffered, OS-written, synchronized, and
checkpoint-covered states. Existing JSONL runs are not rewritten in place.

## Local implementation evidence, 2026-10-29

The frame codec now has three permanent independently constructed Python/Go
fixtures, including a linked run and a standalone counter-boundary segment.
`VerifyRun` enforces complete-run header continuity, global event-ID uniqueness,
backward parents, and source sequences across segments without modifying images.
Only a final header-only segment is allowed; incomplete nonterminal images fail
as corruption. See [storage format](../storage-format.md) for exact semantics.
This ADR remains proposed: durable rotation, blobs, synchronized recovery,
rebuildable v2 index, signed checkpoints and C/toolchain acceptance are unfinished.
