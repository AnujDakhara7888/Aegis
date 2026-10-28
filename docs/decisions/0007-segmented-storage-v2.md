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
