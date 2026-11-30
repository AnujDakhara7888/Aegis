# Repeatable compile-only SBUnix probes

Run from the Aegis root with a trusted Clang executable that supports RISC-V:

```sh
python3 scripts/compile_sbunix_probes.py \
  --clang /opt/homebrew/opt/llvm/bin/clang \
  --output /tmp/aegis-rv64-probes-new
```

The output path must not exist. The runner verifies the bounded source bundle,
then extracts those same verified in-memory bytes into a new private directory.
It snapshots the ABI probe and both C checker cores/headers, records their hashes,
and compiles them against the preserved kernel/libc headers. It never invokes
supplied build scripts. Inputs and output ancestors must be trusted and quiescent;
this is not a concurrent-host defense or a hermetic toolchain.

Each compiler invocation has a 30-second timeout, no shell and a minimal environment.
Commands, compiler path/version/hash, bundle/manifest hashes, source revision/tree,
input/object hashes, diagnostics and timestamps are preserved in JSON. Existing
files/directories/dangling links are never overwritten. Errors after output creation
leave `evidence.json` with `compile_only_passed: false`; invalid bundle/missing
compiler errors occur before output creation. Earlier successful objects remain
available for diagnosis after a later failure; they do not imply overall success.

The ABI probe uses GNU C11 because supplied kernel headers use GNU `asm` and
old-style function declarations. The two independent checker cores retain strict
C11, `-pedantic`, `-Wall -Wextra -Werror`. All three use RV64IMAC/Zicsr/Zifencei,
LP64, medany, freestanding/no-builtin/no-system-header compilation. The runner
identifies ELF headers as 64-bit little-endian RISC-V relocatables with RVC and
soft-float flags; this header check is not complete object validation.

Exit zero means only that these three compilations and ELF header checks passed.
It establishes no linking, resolution of compiler-generated library calls, target
execution, permanent fixture acceptance, clean SBUnix build, passing kernel baseline,
durability or milestone acceptance. Those fields remain explicitly false in evidence.
The compiler's dependencies/configuration and host OS are not pinned. Keep the
[writer prerequisite](decisions/0007-segmented-storage-v2.md) closed and retain the
[known baseline failures](sbunix-source-audit.md).

Seven runner tests in `make check` use fake compiler responses to exercise command
construction, byte snapshots, evidence scope, corrupt inputs, output collisions,
missing tools/objects, failures/timeouts, wrong target headers and tool mutation.
They do not simulate target acceptance. A real Clang run remains an explicit
separate check; `make check` requires no RISC-V compiler.
