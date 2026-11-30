"""Compile-only RV64 probes from verified SBUnix bytes; never link or execute them."""

import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import struct
import subprocess
import tarfile
from datetime import datetime, timezone

import verify_sbunix_source as source

ROOT = Path(__file__).resolve().parents[1]
PROBES = ("scripts/sbunix_abi_probe.c", "scripts/c/event_v2.c", "scripts/c/segment_v2.c")
FLAGS = ("--target=riscv64-unknown-elf", "-march=rv64imac_zicsr_zifencei", "-mabi=lp64",
         "-mcmodel=medany", "-std=c11", "-ffreestanding", "-fno-builtin", "-nostdinc",
         "-Wall", "-Wextra", "-Werror", "-pedantic", "-O2")


def elf_header(data):
    """Reject host, executable, big-endian, non-RV64 and non-soft-float objects."""
    if len(data) < 64 or data[:7] != b"\x7fELF\x02\x01\x01":
        raise ValueError("not ELF64 little-endian version 1")
    kind, machine, version = struct.unpack_from("<HHI", data, 16)
    flags = struct.unpack_from("<I", data, 48)[0]
    if (kind, machine, version) != (1, 243, 1) or flags != 1:
        raise ValueError("not a relocatable RV64 RVC soft-float object")
    if struct.unpack_from("<H", data, 52)[0] != 64:
        raise ValueError("unexpected ELF header size")
    return {"class": "ELF64", "endian": "little", "machine": "RISC-V",
            "type": "relocatable", "flags": flags}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def compile_probes(output, compiler, bundle=source.DEFAULT_BUNDLE):
    # Verify the exact in-memory archive later extracted, rather than reopening
    # a path after validation. Manifest is trusted; this is not authentication.
    manifest_bytes = source.bounded_read(bundle / "manifest.json", source.MAX_MANIFEST)
    archive = source.bounded_read(bundle / "source.tar.gz", source.MAX_ARCHIVE)
    manifest = source.verify_bytes(manifest_bytes, archive)
    executable = shutil.which(str(compiler))
    if executable is None:
        raise ValueError("compiler not found")
    compiler_path = Path(executable).resolve(strict=True)
    compiler_hash = sha(compiler_path.read_bytes())
    # Snapshot project inputs too: evidence identifies the bytes actually compiled.
    inputs = {name: (ROOT / name).read_bytes() for name in PROBES}
    inputs.update({name: (ROOT / name).read_bytes() for name in
                   ("scripts/c/event_v2.h", "scripts/c/segment_v2.h")})
    output = output.absolute()
    output.mkdir(mode=0o700)  # Fail on any existing directory, file or link.
    evidence = {"format": "aegis-rv64-compile-probes-v1",
                "started_utc": datetime.now(timezone.utc).isoformat(),
                "source_revision": manifest["source_revision"],
                "source_tree": manifest["source_tree"],
                "archive_sha256": sha(archive), "manifest_sha256": sha(manifest_bytes),
                "compiler": str(compiler_path), "compiler_sha256": compiler_hash,
                "inputs": {name: sha(data) for name, data in inputs.items()},
                "commands": [], "objects": [], "compile_only_passed": False,
                "linked": False, "target_executed": False,
                "clean_sbunix_build": False, "milestone_accepted": False}
    try:
        copy = output / "source"
        copy.mkdir()
        with tarfile.open(fileobj=io.BytesIO(archive), mode="r:gz") as tar:
            for entry in manifest["files"]:
                path = copy / entry["path"]
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes(tar.extractfile(entry["path"]).read())
        project = output / "project"
        for name, data in inputs.items():
            path = project / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data)

        def run(arguments):
            evidence["commands"].append(arguments)
            # No shell, build scripts, linker, guest or downloaded code execution.
            result = subprocess.run(arguments, capture_output=True, timeout=30,
                                    env={"PATH": os.defpath, "LC_ALL": "C"}, cwd=output)
            log = {"returncode": result.returncode,
                   "stdout": result.stdout.decode("utf-8", errors="replace"),
                   "stderr": result.stderr.decode("utf-8", errors="replace")}
            (output / f"command-{len(evidence['commands'])}.json").write_text(json.dumps(log, indent=2) + "\n")
            if result.returncode:
                raise ValueError(f"compiler command {len(evidence['commands'])} failed")
            return result.stdout

        evidence["compiler_version"] = run([str(compiler_path), "--version"]).decode("utf-8", errors="replace")
        for name in PROBES:
            obj = output / (Path(name).stem + ".o")
            include = copy / ("kernel/include" if name == PROBES[0] else "libc/include")
            # Supplied kernel headers use GNU asm and old-style declarations;
            # retain that ABI dialect without weakening the C11 checker builds.
            flags = (tuple("-std=gnu11" if flag == "-std=c11" else flag
                           for flag in FLAGS if flag != "-pedantic")
                     if name == PROBES[0] else FLAGS)
            run([str(compiler_path), *flags, "-I" + str(include), "-c", str(project / name), "-o", str(obj)])
            data = source.bounded_read(obj, 4 * 1024 * 1024)
            evidence["objects"].append({"name": obj.name, "sha256": sha(data), **elf_header(data)})
        if sha(compiler_path.read_bytes()) != compiler_hash:
            raise ValueError("compiler changed during probes")
        evidence["compile_only_passed"] = True
    except (OSError, ValueError, subprocess.SubprocessError) as exc:
        evidence["error"] = str(exc)
        raise
    finally:
        evidence["finished_utc"] = datetime.now(timezone.utc).isoformat()
        (output / "evidence.json").write_text(json.dumps(evidence, indent=2) + "\n")
    return evidence


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--clang", required=True, help="trusted Clang executable with RV64 support")
    args = parser.parse_args()
    try:
        compile_probes(args.output, args.clang)
    except (OSError, ValueError, subprocess.SubprocessError) as exc:
        parser.exit(1, f"compile-only probes rejected: {exc}\n")
    print("Three RV64 objects verified; no linking, target execution or milestone acceptance.")


if __name__ == "__main__":
    main()
