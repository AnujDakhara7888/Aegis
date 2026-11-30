# Independent C v2 fixture checkers

[event_v2.c](event_v2.c) independently parses the version-two layout from
[the canonical specification](../../docs/canonical-encoding.md) and computes
`SHA256("AEGIS-EVENT-HASH-V2" || canonical_bytes)`. The C implementation does not
invoke Go/Python or generate expected fixture bytes. It checks required versions,
identifier syntax, enums, positive counters/process IDs, presence markers, UTF-8
scalar validity, string/payload limits, attribute ordering/uniqueness/budgets and
exact end of input. It has no heap allocation or I/O. The API requires readable
input and a separate writable 32-byte digest; errors zero the digest. Input bytes
are unchanged. Source labels, parents, predecessor hashes and payload references
have no authenticity or cross-event/blob verification from this API.

[event_v2_host.c](event_v2_host.c) is a host-only test adapter: a stream of u32
big-endian lengths followed by canonical bytes, with one lowercase hash or
`INVALID` line per event. It bounds each input to 128 KiB plus one byte, permits
EOF only between frames, returns 2 for framing/I/O errors and 3 for violated
input/digest invariants. This test protocol is not a kernel-host transport or a
product CLI. It does not implement segment framing, CRC32C, run verification,
recording, signing or recovery.

From the repository root:

```sh
python3 -m unittest discover -s scripts -p test_event_v2_c.py -v
# Optional host sanitizers, using a compiler with the required runtime:
CC=/opt/homebrew/opt/llvm/bin/clang \
AEGIS_C_TEST_FLAGS='-fsanitize=address,undefined -fno-omit-frame-pointer' \
python3 -m unittest discover -s scripts -p test_event_v2_c.py -v
```

The tests run through `make check`, require a host C11 compiler and never rewrite
permanent fixtures. They pass the three canonical-v2 fixtures and the canonical
bodies extracted from permanent segment fixtures directly to C, comparing hashes
to their frozen expectations. Additional tests cover every canonical fixture
truncation, trailing bytes, malformed fields/UTF-8, exact limits and SHA-256
padding boundaries. Generated logical cases use the existing Python encoder and
`hashlib` for expected hashes. These supplement the permanent fixtures.

Compile-only RV64 check, using a separately extracted, verified source bundle
(see [bundle instructions](../../third_party/sbunix-source/README.md)):

```sh
/opt/homebrew/opt/llvm/bin/clang --target=riscv64-unknown-elf \
  -march=rv64imac_zicsr_zifencei -mabi=lp64 -mcmodel=medany \
  -std=c11 -ffreestanding -fno-builtin -nostdinc -Wall -Wextra -Werror \
  -pedantic -O2 -I"$SBUNIX_COPY/libc/include" \
  -c scripts/c/event_v2.c -o /tmp/aegis-event-v2.o
/opt/homebrew/opt/llvm/bin/llvm-readelf -h /tmp/aegis-event-v2.o
/opt/homebrew/opt/llvm/bin/llvm-nm --undefined-only /tmp/aegis-event-v2.o
```

The observed object is ELF64 little-endian RISC-V relocatable, with a compiler-
generated `memcpy` and `memset` references still requiring linkage. No target executable was
linked or run. This is preparatory C work, not independent SBUnix fixture
acceptance, an encoder, a clean source rebuild, kernel
enforcement or a passing baseline. ADRs 0006/0007 remain proposed, and the v2
writer gate stays closed until the documented target acceptance is complete.

## Segment frames

[segment_v2.c](segment_v2.c) independently checks the header and record framing
in [the storage specification](../../docs/storage-format.md). Its bitwise CRC32C
uses the reflected Castagnoli polynomial, initial/final XOR `0xffffffff`, and
covers exactly the header prefix or record length-plus-body. Header checks include
magic/version, bounded run-ID syntax and positive segment/sequence counters.
Record checks include bounded lengths, CRC32C, canonical validation by the C event
checker and equality of the stored domain-separated SHA-256. No Go/Python code is
invoked by either C checker. No heap, filesystem or system calls are used.

The [API](segment_v2.h) consumes one frame at the start of a readable byte span;
trailing bytes are ignored. Success reports the exact consumed length and, for
records, digest. Invalid or incomplete frames return zero outputs. Short framing
returns `TRUNCATED`; an already available invalid length/version returns `INVALID`
before missing later bytes. A complete checksum/canonical/hash failure is invalid.
Neither result authorizes recovery or truncation of a file. Callers supply disjoint
input/output storage and must validate whole-run context separately.

[segment_v2_host.c](segment_v2_host.c) is a host-only batch test adapter. Each
request is ASCII `H` or `R`, u32 big-endian byte count, then bytes; each response is
`OK consumed_length [record_hash]`, `INVALID` or `TRUNCATED`. Inputs are bounded at
128 KiB + 41 bytes. Framing/I/O errors exit 2, violated output/input invariants exit
3. This private test protocol is not the product CLI or kernel-host channel.

```sh
python3 -m unittest discover -s scripts -p test_segment_v2_c.py -v
CC=/opt/homebrew/opt/llvm/bin/clang \
AEGIS_C_TEST_FLAGS='-fsanitize=address,undefined -fno-omit-frame-pointer' \
python3 -m unittest discover -s scripts -p test_segment_v2_c.py -v
# With the same verified SBUNIX_COPY and RV64 flags as the event compile above:
/opt/homebrew/opt/llvm/bin/clang --target=riscv64-unknown-elf \
  -march=rv64imac_zicsr_zifencei -mabi=lp64 -mcmodel=medany \
  -std=c11 -ffreestanding -fno-builtin -nostdinc -Wall -Wextra -Werror \
  -pedantic -O2 -I"$SBUNIX_COPY/libc/include" \
  -c scripts/c/segment_v2.c -o /tmp/aegis-segment-v2.o
```

Ten host tests run in `make check`: permanent bytes and consumed boundaries,
every frame truncation and single-bit change, repaired-CRC attacks against event
bytes/hashes, length/ID/counter/time boundaries, canonical padding/attribute limits,
trailing-frame independence and malformed adapter framing. Generated cases use
Python's independent framing/CRC/hash oracle; permanent fixtures are never changed.

The individual-frame APIs do not establish run
binding, sequence/chain continuity, parent existence, ID uniqueness, source
continuity, whole-segment byte/record limits, blob integrity, signed checkpoints,
durability or source authenticity. A test deliberately accepts an individually
valid record with contradictory history to preserve this distinction. Target
linking/execution and independent target complete-segment acceptance remain unfinished;
host tests and RV64 relocatables do not satisfy the writer prerequisite.

## Whole segments

`aegis_check_segment_v2` in [segment_v2.c](segment_v2.c) verifies a supplied complete
segment against its own header. Alongside framing/canonical/hash validation, it
checks run binding, contiguous recorder sequences, predecessor links, unique event
IDs and source sequence continuity keyed by both source enum and exact instance
bytes. The first sequence of each source in this segment may be any positive
value; subsequent observations must advance by one, including across interleaved
sources. The byte and record maxima are exactly 16 MiB and 10,000. A final event
may use `UINT64_MAX`; extra bytes after recorder exhaustion are invalid. Complete
invalid history takes precedence over a later incomplete suffix.

The caller supplies scratch capacity in `struct aegis_event_v2_links` entries,
separate from input and result storage. No heap, I/O or input mutation occurs.
Scratch holds borrowed pointers into validated input and may be overwritten even
on failure; it is never an authoritative result. Insufficient capacity fails
closed. Capacity zero permits only a header-only segment and a null scratch pointer.
Success returns count and terminal hash (header predecessor when empty). All
failures return zero count/hash; `TRUNCATED` never authorizes repair. ID/source
comparisons are quadratic, bounded by 49,995,000 prior-entry visits. No throughput
or suitability for kernel-stack allocation is claimed. Size scratch explicitly
using `sizeof(struct aegis_event_v2_links)` and keep input quiescent throughout.

The C event parser now exposes borrowed run/event/source/sequence/predecessor
fields through `aegis_check_event_v2_links`, after complete canonical validation.
Its digest and link fields are zero on failure; existing event/frame interfaces
remain supported. The host event adapter checks both event APIs agree.

[segment_verify_host.c](segment_verify_host.c) accepts repeated u32 big-endian
scratch capacities, u32 byte counts, and segment bytes. It returns
`OK record_count terminal_hash`, `INVALID` or `TRUNCATED`. It caps capacity at
10,000 and input at 16 MiB + 1 (so the oversized case reaches the checker).
Exit 2 means malformed adapter framing/I/O; exit 3 means input/output or scratch
boundary invariants failed. Static adapter buffers are host test infrastructure.
This is not a product CLI or authenticated kernel channel.

```sh
python3 -m unittest discover -s scripts -p test_segment_verify_c.py -v
CC=/opt/homebrew/opt/llvm/bin/clang \
AEGIS_C_TEST_FLAGS='-fsanitize=address,undefined -fno-omit-frame-pointer' \
python3 -m unittest discover -s scripts -p '*_c.py' -v
```

Eleven new tests run in `make check`. They consume all permanent segment bytes and
every fixture byte cut, rehashed semantic failures, interleaved/embedded-NUL/Unicode
source lifetimes, counter exhaustion, scratch exhaustion/reuse, retained corruption
beside partial tails, and exact byte/record boundaries. Frozen fixtures are never
regenerated. Generated stress images supplement them using the independent Python
encoder/hash/CRC oracle. The explicit context control accepts a standalone segment
with an external parent, unavailable blob and arbitrary prior anchor: those checks
require complete-run/blob/signature verification. Valid suffix deletion remains
undetectable without a trusted terminal anchor.

Both cores compile against preserved SBUnix headers to RV64 relocatables. The
segment core requires `aegis_check_event_v2_links` and compiler-generated `memcpy`;
the event core requires compiler-generated `memcpy`/`memset`. Linking, target
execution, clean SBUnix rebuilding and the failing prebuilt
baseline investigation remain open. These host checks do not accept ADRs 0006/0007
or open the v2 writer gate.


## Complete runs

`aegis_check_run_v2` verifies ordered byte images of a complete open run using
caller-supplied scratch for the total event count. It checks the expected run ID,
segment numbers starting at one, initial sequence one and zero predecessor,
cross-segment sequence/hash continuity, global unique IDs, backward parents and
source sequences starting at one per enum/instance lifetime. Only the final
segment may be header-only. Each segment retains the exact 16 MiB/10,000-record
limits. Complete retained corruption takes precedence over a later partial record;
nonterminal truncation is invalid, while final truncation returns `TRUNCATED`.
This status never authorizes repair. No partial count/hash is returned on error.

Inputs, the image descriptor array and expected run ID remain unchanged; the
caller must supply quiescent readable inputs and disjoint writable scratch/results.
Scratch entries borrow input spans (now including optional parent IDs) and may
change even on error. Capacity zero/null scratch allows only an empty run.
Comparisons are quadratic in total records, bounded by caller capacity. There is
no allocation, I/O, filesystem discovery, blob/signature verification, source
identity authentication or durability guarantee. Valid terminal suffix deletion
still passes without a trusted external terminal anchor. Existing single-frame
and standalone-segment APIs retain their narrower context and behavior.

[run_verify_host.c](run_verify_host.c) is a host-only batch adapter. Each request
contains u32 big-endian scratch capacity, run-ID byte count, image count, run-ID
bytes, then repeated u32 image sizes and image bytes. It caps capacity at 20,000,
images at eight, run IDs at 129 bytes (to test rejection), individual images at
16 MiB + 1 and combined input at 32 MiB. It reports
`OK count terminal_hash`, `INVALID` or `TRUNCATED`; malformed framing/I/O exits 2,
and input/output/scratch-boundary violations exit 3. Static buffers and this
protocol are test infrastructure, not a product CLI or kernel channel.

```sh
python3 -m unittest discover -s scripts -p test_run_verify_c.py -v
# All C-focused checks, optionally with the sanitizer flags above:
python3 -m unittest discover -s scripts -p '*_c.py' -v
```

Eleven tests consume frozen complete-run fixtures and refuse the standalone
counter-boundary fixture as a complete run. They check every linked-fixture cut,
all generated four-event segment partitions, global parent/ID/source faults with
fresh hashes/CRCs, header binding, interleaved NUL/Unicode source lifetimes,
scratch exhaustion/reuse, exact segment limits and linked continuation beyond
10,000 total records. Explicit controls accept missing blob bytes and deleted
valid suffixes. Fixtures are never regenerated. Host success and RV64 compilation
remain preparatory: target linking/execution, clean rebuilding and baseline
investigation are open, ADRs remain proposed, and the writer gate stays closed.

## Retained-tail inspection

`aegis_inspect_tail_v2` uses the complete-run history checks to inspect either a
complete run or the prefix before an incomplete final record. Success returns
`OK` and a report with retained count/hash, final-segment retained byte boundary
and incomplete byte count. A complete run has zero incomplete bytes. The final
header must be complete; partial headers return `TRUNCATED` with a zero report.
Nonterminal truncation, complete corruption, invalid retained history, over-limit
segments and a fragment after 10,000 complete records fail with a zero report.
Incomplete record bytes establish no authoritative event fields or blob references.

Scratch capacity counts only complete retained events, so capacity zero/null
scratch supports a valid empty run followed by a partial record. Insufficient
capacity for a complete event fails closed. Input images, descriptors and run ID
remain unchanged; scratch may change on error. Inputs must remain quiescent and
disjoint from scratch/results. The core has no allocation or I/O and uses the same
caller-bounded quadratic history comparisons as strict run verification. Existing
strict APIs retain their behavior and still refuse incomplete records.

The existing host adapter accepts `--inspect-tail` to select this API using the
same bounded input protocol. Success adds `retained_bytes incomplete_bytes` after
`OK count terminal_hash`; error responses and exit codes are unchanged. Its guards
check input immutability, scratch capacity, zero failure fields and exact byte
partitioning. It is test infrastructure, not a product recovery command.

```sh
python3 -m unittest discover -s scripts -p test_tail_inspect_c.py -v
```

Eleven tests run through `make check`: every permanent complete-run byte cut with
pinned retained boundaries/counts/hashes; partial headers/nonterminal cuts; all
four-event partitions; rehashed global-history attacks beside fragments; complete
CRC/invalid-length failures; exact scratch/byte/record limits and reuse; Unicode/
NUL source identities; malformed adapter input; unavailable blobs/deleted suffix
controls. Generated stress cases supplement frozen bytes without changing fixtures.

Inspection does not authenticate checkpoints, check blob bytes, prove a crash,
authorize truncation or establish durability. Target linking/execution, clean
SBUnix rebuilding and baseline investigation remain open. Host success and RV64
relocatables do not accept ADRs 0006/0007 or open the v2 writer prerequisite.
