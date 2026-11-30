"""Compile runner failure/evidence tests; fake tools are not target acceptance."""

import json
from pathlib import Path
import struct
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import compile_sbunix_probes as probe


def object_bytes():
    data = bytearray(64)
    data[:7] = b"\x7fELF\x02\x01\x01"
    struct.pack_into("<HHI", data, 16, 1, 243, 1)
    struct.pack_into("<I", data, 48, 1)
    struct.pack_into("<H", data, 52, 64)
    return bytes(data)


class CompileProbeTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.output = self.root / "evidence"
        self.compiler = self.root / "clang"
        self.compiler.write_bytes(b"trusted fake tool identity")
        self.calls = []

    def fake_run(self, command, **kwargs):
        self.calls.append(command)
        self.assertEqual(kwargs["timeout"], 30)
        self.assertEqual(kwargs["cwd"], self.output)
        self.assertNotIn("shell", kwargs)
        if "-o" in command:
            Path(command[-1]).write_bytes(object_bytes())
        return subprocess.CompletedProcess(command, 0, b"fake version\n", b"")

    def run_probes(self, run=None, **kwargs):
        with patch.object(probe.shutil, "which", return_value=str(self.compiler)), \
                patch.object(probe.subprocess, "run", side_effect=run or self.fake_run):
            return probe.compile_probes(self.output, str(self.compiler), **kwargs)

    def evidence(self):
        return json.loads((self.output / "evidence.json").read_text())

    def test_compile_commands_snapshot_and_honest_scope(self):
        evidence = self.run_probes()
        self.assertTrue(evidence["compile_only_passed"])
        for key in ("linked", "target_executed", "clean_sbunix_build", "milestone_accepted"):
            self.assertIs(evidence[key], False)
        self.assertEqual(len(evidence["objects"]), 3)
        self.assertEqual(len(self.calls), 4)
        self.assertEqual(len(list((self.output / "source").rglob("*.*"))) > 0, True)
        self.assertEqual((self.output.stat().st_mode & 0o777), 0o700)
        self.assertIn("-std=gnu11", self.calls[1])
        self.assertNotIn("-pedantic", self.calls[1])
        for command in self.calls[2:]:
            self.assertIn("-std=c11", command)
            self.assertIn("-pedantic", command)
        for command in self.calls[1:]:
            self.assertIn("-c", command)
            self.assertIn("-nostdinc", command)
            self.assertIn("-Werror", command)
            self.assertTrue(command[-3].startswith(str(self.output / "project")))
        for name, expected in evidence["inputs"].items():
            self.assertEqual(probe.sha((self.output / "project" / name).read_bytes()), expected)
        self.assertEqual(evidence, self.evidence())

    def test_reject_existing_outputs_including_dangling_link(self):
        for kind in ("directory", "file", "link"):
            if kind == "directory":
                self.output.mkdir()
            elif kind == "file":
                self.output.write_bytes(b"keep")
            else:
                self.output.symlink_to(self.root / "missing")
            with self.subTest(kind=kind), self.assertRaises(FileExistsError):
                self.run_probes()
            self.assertEqual(self.calls, [])
            if kind == "directory":
                self.output.rmdir()
            else:
                self.output.unlink()

    def test_corrupt_bundle_never_invokes_compiler_or_creates_output(self):
        bundle = self.root / "bundle"
        bundle.mkdir()
        (bundle / "manifest.json").write_bytes((probe.source.DEFAULT_BUNDLE / "manifest.json").read_bytes())
        (bundle / "source.tar.gz").write_bytes(b"bad archive")
        with self.assertRaises(probe.source.InvalidBundle):
            self.run_probes(bundle=bundle)
        self.assertEqual(self.calls, [])
        self.assertFalse(self.output.exists())

    def test_missing_compiler_never_creates_output(self):
        with patch.object(probe.shutil, "which", return_value=None), self.assertRaisesRegex(ValueError, "not found"):
            probe.compile_probes(self.output, "missing")
        self.assertFalse(self.output.exists())

    def test_failed_timeout_and_missing_object_preserve_failed_evidence(self):
        for mode in ("nonzero", "timeout", "missing", "wrong-target"):
            with self.subTest(mode=mode):
                self.output = self.root / mode
                def run(command, **kwargs):
                    if "-c" not in command:
                        return self.fake_run(command, **kwargs)
                    if mode == "timeout":
                        raise subprocess.TimeoutExpired(command, 30)
                    if mode == "wrong-target":
                        Path(command[-1]).write_bytes(b"host object")
                    return subprocess.CompletedProcess(command, int(mode == "nonzero"), b"", b"diagnostic")
                with self.assertRaises((OSError, ValueError, subprocess.SubprocessError)):
                    self.run_probes(run)
                evidence = self.evidence()
                self.assertFalse(evidence["compile_only_passed"])
                self.assertIn("error", evidence)
                self.assertEqual(len(evidence["commands"]), 2)
                self.assertEqual(evidence["objects"], [])

    def test_compiler_mutation_is_failure(self):
        def run(command, **kwargs):
            result = self.fake_run(command, **kwargs)
            self.compiler.write_bytes(b"changed tool")
            return result
        with self.assertRaisesRegex(ValueError, "compiler changed"):
            self.run_probes(run)
        self.assertFalse(self.evidence()["compile_only_passed"])

    def test_elf_header_rejects_wrong_abi_and_incomplete_headers(self):
        valid = object_bytes()
        self.assertEqual(probe.elf_header(valid)["machine"], "RISC-V")
        cases = [valid[:n] for n in range(64)]
        for offset, value in ((0, 0), (4, 1), (5, 2), (6, 0), (16, 2), (18, 62),
                              (20, 2), (48, 5), (48, 3), (48, 0), (52, 63)):
            changed = bytearray(valid)
            changed[offset] = value
            cases.append(bytes(changed))
        for case in cases:
            with self.subTest(case=case), self.assertRaises(ValueError):
                probe.elf_header(case)


if __name__ == "__main__":
    unittest.main()
