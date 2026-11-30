# Supplied SBUnix source intake — 2026-11-13

The owner supplied `/Users/anujdakhara/Downloads/os` after today's initial gate
assessment. Actual SBUnix source is now available and inspected. This replaces
the current missing-source blocker; it does not complete Phase 1A, authorize
Phase 1B implementation, or change either missed push gate. This review supports
the existing Phase 1A source/toolchain prerequisite only. No supplied file was
modified and no Aegis enforcement was added.

## Provenance and reproduction boundary

- Supplied Git revision: `8aed0ebd2f921f5cbcaf95ec2a962a570f638700`, branch `main`,
  subject `Base OS`; native commit date October 28, 2026. No remote was contacted.
- All 202 tracked files match that revision (`git diff --exit-code HEAD --`).
  The working tree also has untracked `Makefile.local` and ignored source/build
  files. A clean Git status alone would not identify all supplied build inputs.
- `.gitignore:2` excludes `/bin/`. The local userspace tree contains 119 C sources
  and one header, including init, shell and tests; none is pinned by the commit.
  SHA-256 of sorted lines `SHA256(file) + "  " + relative_path + "\n"` for every
  regular `.c`, `.h`, `.S` or `.rs` file below `bin/` is
  `7d8fb14aa8bbed07e3d8bebfda7b063b471ef1d6bb7c5da04df7a7393ca1a89a`.
  Relative paths use `/` and include `bin/`; this is an integrity inventory, not
  a replacement for preserving/versioning those source bytes.
- `bin/init/init.c` SHA-256:
  `42d96cef3c019b87822322373102dbfdb340c5fbe95f404345c6ff46187133a3`.
  `bin/sh/sh.c` SHA-256:
  `8fa7b28f2fcb686a0337865e4ec85909a8c7f20b020d052fe2f65deba91014a9`.
- `Makefile.local` SHA-256:
  `f97a22d45b734352741e5b663c76fb8b0d3f22d5d38c4ac7b2233fa681fe8286`.
  It relaxes only `unused-but-set-variable` from `-Werror` and documents a
  Homebrew `riscv64-elf-` prefix. It is not part of the pinned revision.
- The tracked license is MIT, copyright 2026 Kailash Anand. This identifies the
  supplied license; dependency and complete publication license review remain open.

## Source preservation follow-through — 2026-11-15

The [source-only bundle](../third_party/sbunix-source/README.md) now preserves all
202 tracked files, all 120 ignored userspace source files and `Makefile.local`
without modifying the supplied checkout. Its per-file manifest separates local
inputs from the supplied revision. Offline verification checks bounded archive
membership/types, content SHA-256, tracked Git blob IDs and reconstructed Git tree
`37cdc192f314e2060d62f33d23f9490b0aeea04f`. All 323 files were compared byte-for-byte
with the supplied source at capture; the 202 tracked objects also match its Git
revision. The archive includes the supplied MIT license and no generated binaries.

This resolves source-byte preservation, not target toolchain/link support, clean
build reproduction, independent C fixture acceptance or the observed failing
prebuilt baseline. The source archive has normalized container metadata, not new
Git/source dates. The repository manifest is trusted input, not a signature or an
independent provenance attestation. Extraction instructions use a separate empty
temporary directory; build only in that copy. Optional third-party packages and
toolchains remain outside this audited default C source set.

## Repeatable source identity — 2026-11-15

The checked-in [source manifest](sbunix-source-manifest.json) pins the inspected
revision and 323 file identities: 202 tracked files, 120 local userspace files,
and `Makefile.local`. Each entry records its path, tracked/local origin, size,
executable flag and SHA-256. The [read-only checker](../scripts/check_sbunix_source.py)
compares the supplied checkout with this explicit inventory:

```sh
python3 scripts/check_sbunix_source.py /Users/anujdakhara/Downloads/os
```

It requires the Git checkout root, the same HEAD and unchanged tracked contents.
It inventories all tracked regular files plus every file under `bin`, `kernel`,
`libc`, `rootfs` and `tools`, and the optional local override. It rejects missing,
extra, renamed or changed inventoried files, executable-flag changes, symlinks,
nonregular entries and tracked submodules. Git index refresh and filesystem-monitor
hooks are disabled. The command never regenerates the expected manifest, updates
source files, fetches, builds or runs the supplied OS. Tests use temporary source
inventories and do not simulate kernel behavior.

This requires a trusted, quiescent checkout; it supplies no concurrent-host or
snapshot guarantee. Generated `build/` artifacts and extra files outside the
listed trees are excluded unless tracked. Empty directories, filesystem metadata
other than the executable flag, environment, compiler/linker binaries, external
dependencies and build-command arguments are not pinned. It is an integrity
inventory, not a complete build-input closure or source archive; source-byte
preservation is handled separately. Matching it neither establishes
source-to-prebuilt correspondence nor satisfies independent target C fixture
acceptance. A deliberate source update requires review of both inventory changes
and the corresponding actual source bytes; do not refresh hashes to hide drift.

## Source map

Paths and line numbers below refer to the supplied revision unless marked
**ignored local source**. They are source citations, not claims of executed tests.

| Area | Actual source and implications |
|---|---|
| Target/build | `Makefile:4–9,37–55,65–85`: GNU RISC-V bare-metal tools, `rv64imac_zicsr_zifencei`, `lp64`, medany, freestanding. `kernel/kernel.ld:1–10`: ELF RISC-V entry `_start` at `0x80200000`. |
| Process identity/lifetime | `kernel/include/proc.h:39–60`: PCB has PID, generation and user-mode flag, but no Aegis run or capability. `kernel/proc.c:122–198` allocates a PCB page and stack, assigns PID/generation and links the process. `kernel/exec.c:120–241` loads a user ELF and prepares its VM/stdio. |
| Fork/cleanup | `kernel/proc.c:233–338` copies user context, shares COW pages and duplicates file descriptors. `kernel/proc.c:71–115` unlinks, closes descriptors and frees VM/stack/PCB. Any future Aegis authority needs explicit fork/exec/exit behavior, independent of ordinary inheritable descriptors. Generation wrap/exhaustion is not yet an Aegis guarantee. |
| Syscall ABI | `libc/syscall.c:15–49`: `ecall`, number in `a7`, arguments in `a0` onward, result in `a0`. `kernel/include/syscall.h:4–41,104–113` defines numbers/trap slots; open=4, fork=9, execv=24. `kernel/trap.c:101–109` advances `sepc`, dispatches and stores result. `kernel/syscall.c:1421` dispatches; `libc/syscall_priv.h:9–15` converts negative errno to `-1`/`errno`. This is a custom ABI, not Linux syscall numbering. |
| User memory | `kernel/syscall.c:39–49` bounds path copying. `kernel/vmem.c:252–304` checks user ranges, walks each page, checks user/read/write permissions and copies via the kernel mapping. A future authorization check must use the copied/resolved object before any effect. |
| Scheduler | `kernel/proc.c:545–595` selects runnable processes, changes SATP and context-switches. `kernel/timer.c:16–43` increments global ticks, wakes sleepers and yields; this is not per-process CPU accounting or an Aegis CPU budget. Interrupt masking/list comments assume a single hart; no SMP guarantee is established. |
| Allocator | `kernel/pmem.c:50–93` allocates zeroed 4096-byte pages, manages reference state and counts free pages. There is no per-run physical-page ledger here. `kernel/vma.c:150` and `kernel/syscall.c:1003` use the stack limit. |
| Filesystem/denial hook | `kernel/syscall.c:216–269` copies/resolves the open path and can create/truncate before returning an FD. `kernel/fs/vfs.c:110–185` resolves cwd/mount/path components. A future denial must precede create/truncate and address aliases/resolved identity. `kernel/syscall.c:1376–1381` implements UID/GID as single-user stubs; they cannot authenticate a privileged audit reader. |
| Devices/channel | `kernel/drivers/uart.c:23–39` polls UART TX and enables RX; `:42–109` is a terminal input ring, not an audit ring. `kernel/printk.c` and `kernel/fs/devfs.c:56–61` send kernel logs and userspace console bytes through `write_char`. `kernel/syscall.c:100–134` also has an fd 1/2 UART fallback. Ordinary console output is forgeable by userspace. |
| Virtio/QEMU | `kernel/drivers/virtio_disk.c:62–160` supplies a virtio-blk PCI driver. `Makefile:99–106` attaches block, GPU and network devices to QEMU `virt` with default firmware and `-nographic`. Attached devices do not establish a virtio-console/network audit driver; no dedicated audit channel or privileged reader was found. |
| Existing tests | `kernel/kernel.c:63–69` runs boot selftests before the scheduler; `kernel/selftest.c:982–1035` reports results but only warns on failure. **Ignored local source** `bin/init/init.c:39–183` runs 99 userspace programs, counts exit status, then starts a shell even if tests fail. QEMU exit or reaching a prompt alone is not a passing gate. |
| Resource limits | `kernel/include/resource.h` lists resource IDs; `kernel/syscall.c:51–63` checks FD counts and `:1146–1163` permits users to raise hard limits. CPU/process/page/channel-byte budgets are not established merely by resource constants or rlimit storage. Aegis must use separate trusted, non-raisable enforcement when its phase is authorized. |

## Toolchain checks actually executed

The expected `riscv64-unknown-elf-*` GCC toolchain, alternative
`riscv64-elf-gcc`, course `/opt/shared/riscv-toolchain/bin`, Docker and Podman were
not found in the inspected environment. Apple Clang 21's listed targets exclude
RISC-V. Homebrew Clang **22.1.7** at `/opt/homebrew/opt/llvm/bin/clang` does support
RISC-V; it successfully compiled the actual `kernel/syscall.c` with the supplied
headers and compiled [the ABI probe](../scripts/sbunix_abi_probe.c) to an RV64
little-endian relocatable ELF object. The probe checks LP64, process/word sizes,
PCB page fit, selected syscall numbers and trap slots. It refuses host targets.

Reproduce the compile-only probe from the Aegis root:

```sh
SBUNIX_ROOT=/Users/anujdakhara/Downloads/os
/opt/homebrew/opt/llvm/bin/clang --target=riscv64-unknown-elf \
  -march=rv64imac_zicsr_zifencei -mabi=lp64 -mcmodel=medany \
  -ffreestanding -fno-builtin -nostdinc -Wall -Werror \
  -I"$SBUNIX_ROOT/kernel/include" -c scripts/sbunix_abi_probe.c \
  -o /tmp/aegis-sbunix-abi-probe.o
/opt/homebrew/opt/llvm/bin/llvm-readelf -h /tmp/aegis-sbunix-abi-probe.o
```

The full GNU build was not run. No RISC-V GNU or LLD linker was discovered in
the inspected tool locations. A separate Clang link attempt selected the host
linker and failed with `ld: unknown options: -Bstatic`. The source Makefile's
GNU-only `-fno-tree-switch-conversion` is not part of the Clang compile probe;
these commands are not evidence that the original build works with Clang.
An independently implemented C event/segment checker and target execution of
the permanent fixtures remain required. Compiling syscall code and ABI assertions
does not satisfy that acceptance or accept ADRs 0006/0007.

## Observation of supplied prebuilt artifacts

QEMU **11.1.1** booted the supplied prebuilt image. The artifacts were not rebuilt
and their correspondence to the source is unverified:

| Supplied artifact | SHA-256 before and after execution |
|---|---|
| `build/kernel.elf` | `ab0df686752f220bedb1092a74ba8c7216832447bd5a2ae42aee9aada7a8d9e7` |
| `build/disk.img` | `4b1d66118d87b7925f3b8259a15531a469f174d7c65df931dd2f8bbc8203c87d` |

The bounded observation used `-snapshot`, no NIC, no graphical display, serial
stdio and no monitor. It attached only the block device from the source recipe;
the GPU/network device configuration was omitted. It reached the shell in about
23.5 seconds and was then terminated by the observer. No supplied artifact changed.
The captured output reported:

```text
[SELFTEST] Results: 261 passed, 0 failed
FAIL  sbrk exhaustion returns -ENOMEM
FAIL  fork exhaustion returns -ENOMEM
oom_test: 1 passed, 2 failed
init: '/bin/oom_test' exited with status 256
init: 98/99 tests passed
Starting /bin/sh
```

This is a failing baseline, not clean-checkout reproduction, a benchmark, fixture
acceptance, or an Aegis kernel test. `bin/oom_test/oom_test.c` bounds its attempts
at 8192 pages and 256 children; no cause or fix is established by this observation.
Do not remove the test or claim all tests pass. Preserve/version userspace inputs,
provide a working target linker/toolchain, rebuild, and investigate the failure
before accepting a kernel baseline. The existing console is not a trusted audit
channel, and no process/run binding, capability, kernel denial, audit ring, bridge
or Go ingestion/display is implemented.

Phase 1A remains incomplete and local. Revised milestone gate dates are still
needed. No later phase, push, tag, release or deployment is authorized by this intake.

## Repeatable prebuilt baseline observation — 2026-11-16

The [bounded observer](../scripts/observe_sbunix_baseline.py) repeats only the
previously audited prebuilt experiment. It requires the exact kernel/disk SHA-256
values above, rejects static nonregular inputs, runs QEMU without guest input,
uses snapshot disk writes, no NIC/display/monitor and a single hart with explicit
128 MiB RAM. It bounds time (45 seconds by default, at most 120) and captured output
(4 MiB), stops at a complete shell-start line and terminates/reaps QEMU. It writes
raw console bytes and JSON evidence into a new private output directory. Existing
output directories are rejected. Keep the trusted input files quiescent; this does
not defend against a hostile host or concurrent replacement.

```sh
python3 scripts/observe_sbunix_baseline.py \
  --kernel /Users/anujdakhara/Downloads/os/build/kernel.elf \
  --disk /Users/anujdakhara/Downloads/os/build/disk.img \
  --output /tmp/aegis-sbunix-baseline-new --timeout 45
```

Exit 0 means only observed complete 261/261 kernel and 99/99 user summaries without
recognized failure lines, with unchanged artifacts and no early nonzero QEMU exit.
Exit 1 means failed/incomplete observation; exit 2 means an input/observer error.
Missing, repeated, malformed or reordered summaries, timeout, output exhaustion,
explicit failures and panics fail closed. Ordinary test descriptions containing
“without panic” are not panic reports. The command and QEMU executable SHA-256,
artifact/console hashes, elapsed time, stop reason and counts are recorded.
Default firmware and tool dependencies are not a pinned build environment.
Console output remains forgeable; even exit 0 is never source-to-binary verification,
independent C fixture acceptance, a trusted channel or milestone acceptance.

Source-level investigation narrows the next question without establishing a fix:
**local ignored source** `bin/oom_test/oom_test.c:24–34` attempts at most 8,192
4096-byte heap pages (32 MiB) before requiring ENOMEM. Lines 36–51 attempt at most
256 children before requiring ENOMEM. Reaching either loop bound with successful
allocations leaves its error sentinel zero and fails its assertion. Tracked
`kernel/include/pmem.h:3–5` fixes RAM from `0x80000000` to `0x88000000` (128 MiB),
and `kernel/kernel.c:32` initializes the allocator to that fixed end; it does not
size the allocator from the QEMU command. These bounds suggest test assumptions
need investigation in a clean source build; they do not prove the executed binary
matches this source, actual allocation counts or an allocator defect. Do not lower
QEMU RAM below the kernel's fixed bound or remove/weaken the assertions to get a
passing result. No supplied source or baseline artifact was changed.

Observer tests exercise synthetic console parsing and ordinary child-process
lifecycle only. They are not simulated SBUnix tests or enforcement evidence. Real
QEMU observation is explicit and separate from `make check`; the known-failing
baseline must never be relabeled as a passing automated kernel gate.

## Independent C preparation — 2026-11-24

The independent [C canonical event checker](../scripts/c/README.md) now passes
host permanent-fixture and malformed/boundary tests, including sanitizers. Its
core compiled with Clang 22.1.7, audited RV64/LP64/medany flags, `-ffreestanding
-fno-builtin -nostdinc`, C11 and strict warnings against the preserved supplied
`libc/include` in `/tmp/aegis-c-rv64-20261124-xxkm0o8e`. The source-only bundle was
verified before extraction, and the original supplied checkout still matches all
323 pinned identities. No supplied source was modified.

`llvm-readelf` identifies ELF64 little-endian RISC-V relocatable; `llvm-nm` shows
a compiler-generated `memcpy` reference. This is compile-only evidence. No working
target linker, target executable/fixture execution, C segment checker, clean kernel
rebuild or new QEMU result was established. Earlier failed/incomplete prebuilt
observations remain unresolved. The Phase 1A writer prerequisite and proposed ADR
statuses are unchanged; later phases still require complete/pushed Phase 1A.

## Independent C whole-segment preparation — 2026-11-26

The [whole-segment C checker](../scripts/c/README.md#whole-segments) now passes
host permanent-byte, semantic-history, truncation, counter/scratch and exact-limit
tests, including host sanitizers. It has single-segment context only, with no
parent/blob/signed-state checks. Both final cores compiled against verified
extracted SBUnix libc headers to ELF64 little-endian RV64 relocatables with
Clang 22.1.7, audited RV64/LP64/medany flags and strict warnings. Event core has
unresolved compiler-generated `memcpy`/`memset`; segment core requires `memcpy`
and `aegis_check_event_v2_links`. Commands/headers are recorded under
`/tmp/aegis-c-rv64-20261126-3_5h26hy`.

The supplied 323-file checkout identity and offline source bundle still verify.
No target linker was found in inspected LLVM/Homebrew/Downloads locations. No
target executable, fixture execution, clean source rebuild or QEMU rerun is
claimed. Host preparation does not resolve target acceptance or the previously
failing/incomplete prebuilt baseline. Phase 1A and the writer gate stay incomplete.

## Independent C framing preparation — 2026-11-25

The [C header/record decoders](../scripts/c/README.md#segment-frames) now pass host
permanent-frame, truncation, mutation and boundary tests, including sanitizers.
The actual supplied 323-file identity and offline bundle still match. A separate
verified extraction under `/tmp/aegis-c-rv64-20261125-f9cv63bh` compiled the event
and frame cores with Clang 22.1.7, RV64/LP64/medany, freestanding C11 and strict
warnings against preserved libc headers. `llvm-readelf` confirms ELF64 little-endian
RISC-V relocatables. The frame object references `aegis_check_event_v2`; the event
object references compiler-generated `memcpy`. No executable was linked or run.

No target linker was found in inspected LLVM/Homebrew locations. Complete C
segment/run verification, independent target execution, clean rebuilding and the
earlier failing/incomplete baseline investigation remain unresolved. No supplied
source or prebuilt artifact changed, no new QEMU observation is claimed and no
kernel feature was implemented. Phase 1A remains incomplete/unpushed; Phase 3's
calendar window cannot waive prerequisites. Revised gate dates are required.


## Independent C complete-run preparation — 2026-11-29

The [C complete-run checker](../scripts/c/README.md#complete-runs) now passes host
permanent-run/cut, partition, global history, scratch and exact-limit tests, with
host sanitizers. Both final cores compiled against verified preserved libc headers
to ELF64 little-endian RV64/LP64 relocatables with audited freestanding medany flags
and strict C11 warnings as errors. Event requires `memcpy`/`memset`; segment requires
`aegis_check_event_v2_links`/`memcpy`. Commands/headers are in
`/tmp/aegis-c-run-rv64-20261129-qp7pye78`. The separately committed
[compile runner](sbunix-compile-probes.md) also passed on final ABI/event/segment
inputs, preserving objects and identities in `/tmp/aegis-rv64-run-checker-20261129`.

All 323 supplied checkout identities and the source-only bundle still verify.
No target linker was found in inspected LLVM/Homebrew/Rust/Downloads paths.
No linking, target fixture execution, clean rebuild or new QEMU observation is
claimed; earlier failed/incomplete baseline results remain unresolved. Host C
complete-run validation does not resolve source/toolchain acceptance or open the
Phase 1A writer gate. ADRs remain proposed, later phases remain gated and revised
milestone dates are needed before any push.
