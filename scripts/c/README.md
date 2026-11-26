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
generated `memcpy` reference still requiring linkage. No target executable was
linked or run. This is preparatory C work, not independent SBUnix fixture
acceptance, an encoder, a segment checker, a clean source rebuild, kernel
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

These are frame decoders, not a segment/run verifier. They do not establish run
binding, sequence/chain continuity, parent existence, ID uniqueness, source
continuity, whole-segment byte/record limits, blob integrity, signed checkpoints,
durability or source authenticity. A test deliberately accepts an individually
valid record with contradictory history to preserve this distinction. Target
linking/execution and independent complete-segment acceptance remain unfinished;
host tests and RV64 relocatables do not satisfy the writer prerequisite.
