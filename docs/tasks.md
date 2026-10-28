# Granular acceptance checklist

## Current assignment
- [x] Inspect workspace, instructions, Git state, Go/Python versions.
- [x] Present tree, assumptions, format and checklist before edits.
- [x] Define repository layout, module, license, ignore rules and Make targets.
- [x] Write architecture, event/canonical/storage/recovery/signature contracts.
- [x] Write threat model, limitations, kernel spike, roadmap and ADRs.
- [x] Implement stable typed enums, event/input types and bounded validation.
- [x] Reject ambiguous JSON and recorder-owned fields in client input.
- [x] Implement canonical encoder with explicit absence and sorted attributes.
- [x] Freeze independent Go/Python-checked golden vectors.
- [x] Implement domain-separated SHA-256 chain calculation.
- [x] Test boundaries, all field sensitivity, enum coverage and invalid inputs.
- [x] Run gofmt, unit tests, race detector, vet and Python unittest checks.
- [x] Record actual results, limitations, commit sequence and next task.

## Remaining recorder acceptance tests (future)

### Milestone 1 storage slice — complete

- [x] Implement strict read-only verification for open logs and referenced blobs.
- [x] Classify incomplete, complete-without-newline, and corrupt final records.
- [x] Implement explicit recovery without discarding complete invalid records.
- [x] Publish content-addressed payloads with file and directory synchronization.
- [x] Serialize per-run appends and assign authoritative recorder fields.
- [x] Return identical event-ID retries and reject conflicting retries.
- [x] Build and atomically replace a fully derived index.
- [x] Reopen runs and rebuild a deleted or invalid index from authoritative state.
- [x] Test concurrent ordering, parent rules, mutation, deletion, and reordering.
- [x] Test missing/replaced blobs, partial writes, sync failure, and lost response.
- [x] Run formatting, all tests, race detection, vet, and Python vector checks.
- [x] Update storage/recovery docs and project-state with executed evidence.

### Milestone 2A signed sealing — complete

- [x] Freeze canonical manifest and blob-set bytes with Go/Python vectors.
- [x] Implement strict manifest types, validation, JSON, signing, and verification.
- [x] Generate and durably store a private recorder key pair with restrictive modes.
- [x] Seal empty and populated runs atomically under the per-run append lock.
- [x] Make equal seal retries idempotent and conflicting retries fail closed.
- [x] Verify sealed content against a caller-supplied expected public key.
- [x] Detect event, terminal-suffix, blob, manifest, signature, and wrong-key changes.
- [x] Reject append and recovery after a manifest is published.
- [x] Inject ambiguous manifest publication and lost-response failures.
- [x] Run formatting, tests, race detection, vet, and both vector checkers.
- [x] Update architecture, threat model, limitations, and project state.

### Remaining Milestone 2 work

- [ ] Authenticate non-health routes; enforce body/header/time limits.
- [ ] End-to-end deterministic invoice trace with causal edges, mock labels.

### Phase 0B cross-layer design correction — active

- [x] Re-inspect the complete runtime repository and verify the SBUnix source is absent.
- [x] Preserve event/storage/manifest v1 rather than silently rewriting frozen bytes.
- [x] Propose event schema v2 and segmented storage v2 as separate versions.
- [x] Define replay/side-effect, capability/budget, and transport decision contracts.
- [x] Add proposed ADRs for event v2, segments, transport, capabilities, replay,
  trusted proxy, and optional transparency.
- [x] Expand the threat model and limitations without claiming kernel support.
- [ ] Obtain the exact SBUnix repository, branch/commit, and build instructions.
- [ ] Inspect user processes, syscalls, process structure, scheduler, allocator,
  filesystem, devices, QEMU configuration, host communication, and tests.
- [ ] Complete event v2 acceptance with an independent C checker on the verified
  SBUnix toolchain.
- [x] Freeze proposed event v2 bytes in Go/Python with three permanent vectors;
  keep ADR 0006 proposed until the independent C checker runs with SBUnix tooling.
- [ ] Complete segment v2 acceptance with permanent fixtures, rotation, recovery,
  checkpoint details, and independent format verification.
- [x] Implement and test the proposed segment header, bounded record, CRC32C,
  strict event decode, event hash, run/sequence/source/chain, and truncation checks.
- [ ] Add permanent segment fixtures, file rotation, synchronized append/recovery,
  signed checkpoints, and complete cross-segment verification.
- [ ] Decide the disposable SQLite driver and dependency policy.
- [ ] Reorder or disable obsolete scheduled work that bypasses the kernel gate.

### Phase 1B thin-kernel go/no-go

- [ ] Bind one real SBUnix user process to an Aegis run.
- [ ] Install one process-bound capability and deny one unauthorized operation.
- [ ] Emit a structured denial through a bounded kernel ring and verified channel.
- [ ] Ingest, canonicalize, segment, verify, and display the denial in Go.
- [ ] Automate the complete QEMU path and framing/correlation failure cases.
