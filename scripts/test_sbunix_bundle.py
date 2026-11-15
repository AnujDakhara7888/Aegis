"""Offline source-preservation checks, including hostile archive inputs."""

import copy
import gzip
import hashlib
import io
import json
from pathlib import Path
import subprocess
import sys
import tarfile
import tempfile
import unittest
from unittest.mock import patch

import verify_sbunix_source as source


def sha(data):
    return hashlib.sha256(data).hexdigest()


def make_archive(items):
    raw = io.BytesIO()
    with tarfile.open(fileobj=raw, mode="w", format=tarfile.USTAR_FORMAT) as tar:
        for info, data in items:
            tar.addfile(info, io.BytesIO(data) if info.isreg() else None)
    return gzip.compress(raw.getvalue(), mtime=0)


class SourceBundleTests(unittest.TestCase):
    def setUp(self):
        self.items = []
        files = []
        for name, data in [("LICENSE", b"license\n"), ("bin/init/init.c", b"int main(void) { return 0; }\n"),
                           ("kernel/kernel.c", b"void start(void) {}\n")]:
            info = tarfile.TarInfo(name)
            info.size = len(data)
            info.mode = 0o644
            self.items.append((info, data))
            entry = {"path": name, "origin": "local" if name.startswith("bin/") else "tracked",
                     "mode": "100644", "size": len(data), "sha256": sha(data)}
            if entry["origin"] == "tracked":
                entry["git_blob"] = hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()
            files.append(entry)
        self.archive = make_archive(self.items)
        self.manifest = {"format": source.FORMAT, "source_revision": "8" * 40,
                         "source_tree": source.tracked_tree(files), "archive_sha256": sha(self.archive),
                         "files": files}

    def verify(self, manifest=None, archive=None):
        return source.verify_bytes(json.dumps(self.manifest if manifest is None else manifest).encode(),
                                   self.archive if archive is None else archive)

    def reject_archive(self, items):
        archive = make_archive(items)
        manifest = copy.deepcopy(self.manifest)
        manifest["archive_sha256"] = sha(archive)
        with self.assertRaises(source.InvalidBundle):
            self.verify(manifest, archive)

    def test_pinned_bundle(self):
        bundle = source.DEFAULT_BUNDLE
        before = {p.name: p.read_bytes() for p in bundle.iterdir() if p.is_file()}
        manifest = source.verify_bundle()
        self.assertEqual(manifest["source_revision"], "8aed0ebd2f921f5cbcaf95ec2a962a570f638700")
        self.assertEqual(manifest["source_tree"], "37cdc192f314e2060d62f33d23f9490b0aeea04f")
        self.assertEqual(len(manifest["files"]), 323)
        self.assertEqual(sum(e["origin"] == "tracked" for e in manifest["files"]), 202)
        local = [e for e in manifest["files"] if e["origin"] == "local"]
        self.assertEqual(len(local), 121)
        self.assertEqual(sum(e["path"].startswith("bin/") for e in local), 120)
        self.assertIn("Makefile.local", [e["path"] for e in local])
        self.assertEqual(sum(e["size"] for e in manifest["files"]), 1297923)
        checkout = json.loads((bundle.parents[1] / "docs/sbunix-source-manifest.json").read_text())
        self.assertEqual(checkout["revision"], manifest["source_revision"])
        self.assertEqual(checkout["files"], [
            {"path": e["path"], "origin": e["origin"], "executable": e["mode"] == "100755",
             "size": e["size"], "sha256": e["sha256"]} for e in manifest["files"]
        ])
        with tarfile.open(fileobj=io.BytesIO(before["source.tar.gz"]), mode="r:gz") as tar:
            self.assertEqual(tar.extractfile("LICENSE").read(), before["LICENSE"])
        self.assertEqual(before, {p.name: p.read_bytes() for p in bundle.iterdir() if p.is_file()})

    def test_valid_and_cli(self):
        self.assertEqual(self.verify(), self.manifest)
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "manifest.json").write_text(json.dumps(self.manifest))
            (root / "source.tar.gz").write_bytes(self.archive)
            result = subprocess.run([sys.executable, str(Path(source.__file__)), directory],
                                    capture_output=True, text=True, timeout=10)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn("Verified 3 source files (1 local inputs)", result.stdout)
            (root / "source.tar.gz").write_bytes(self.archive[:-1])
            result = subprocess.run([sys.executable, str(Path(source.__file__)), directory],
                                    capture_output=True, text=True, timeout=10)
            self.assertEqual(result.returncode, 1)
            self.assertEqual(result.stdout, "")
            self.assertIn("rejected", result.stderr)
            self.assertEqual(sorted(p.name for p in root.iterdir()), ["manifest.json", "source.tar.gz"])

    def test_manifest_schema(self):
        cases = []
        for field, value in [("format", "other"), ("source_revision", "x" * 40),
                             ("source_tree", "0" * 40), ("archive_sha256", "0" * 64),
                             ("files", []), ("files", {}), ("files", [False])]:
            manifest = copy.deepcopy(self.manifest)
            manifest[field] = value
            cases.append(manifest)
        manifest = copy.deepcopy(self.manifest)
        manifest["extra"] = 1
        cases.append(manifest)
        manifest = copy.deepcopy(self.manifest)
        del manifest["format"]
        cases.append(manifest)
        cases.extend([[], None])
        for manifest in cases:
            with self.subTest(manifest=manifest), self.assertRaises(source.InvalidBundle):
                source.verify_bytes(json.dumps(manifest).encode(), self.archive)
        encoded = json.dumps(self.manifest).encode()
        for invalid in (b"{", b"\xff", encoded.replace(b'"format":', b'"format": 1, "format":')):
            with self.subTest(invalid=invalid[:20]), self.assertRaises(source.InvalidBundle):
                source.verify_bytes(invalid, self.archive)

    def test_file_schema_and_paths(self):
        for field, values in {
            "path": ["/LICENSE", "../LICENSE", "a/../LICENSE", "a//b", "a/./b", "a\\b", "", ".git/config",
                     "name\nline", "x" * 241, [], None],
            "origin": ["other", None, []], "mode": ["100600", "120000", 644],
            "size": [-1, True, 1.5, source.MAX_FILE + 1], "sha256": ["A" * 64, None],
            "git_blob": ["0", None]
        }.items():
            for value in values:
                manifest = copy.deepcopy(self.manifest)
                manifest["files"][0][field] = value
                with self.subTest(field=field, value=value), self.assertRaises(source.InvalidBundle):
                    self.verify(manifest)
        for change in ("duplicate", "order", "license", "extra-field", "parent"):
            manifest = copy.deepcopy(self.manifest)
            files = manifest["files"]
            if change == "duplicate":
                files.insert(1, copy.deepcopy(files[0]))
            elif change == "order":
                files.reverse()
            elif change == "license":
                del files[0]
            elif change == "extra-field":
                files[0]["extra"] = 1
            else:
                files[1]["path"] = "LICENSE/child"
            with self.subTest(change=change), self.assertRaises(source.InvalidBundle):
                self.verify(manifest)

    def test_archive_members(self):
        self.reject_archive(self.items[:-1])
        self.reject_archive(list(reversed(self.items)))
        self.reject_archive(self.items + [self.items[0]])
        extra = tarfile.TarInfo("build/kernel.elf")
        extra.mode = 0o644
        self.reject_archive(self.items + [(extra, b"")])
        for kind in (tarfile.SYMTYPE, tarfile.LNKTYPE, tarfile.DIRTYPE, tarfile.FIFOTYPE, tarfile.CHRTYPE):
            items = copy.deepcopy(self.items)
            info, data = items[0]
            info.type = kind
            info.size = 0
            info.linkname = "/tmp/elsewhere" if kind in (tarfile.SYMTYPE, tarfile.LNKTYPE) else ""
            with self.subTest(kind=kind):
                self.reject_archive(items)
        for field, value in [("uid", 1), ("gid", 1), ("mtime", 1), ("uname", "user"),
                             ("gname", "group"), ("mode", 0o4755), ("name", "../LICENSE")]:
            items = copy.deepcopy(self.items)
            setattr(items[0][0], field, value)
            with self.subTest(field=field):
                self.reject_archive(items)

    def test_content_and_git_identity(self):
        items = copy.deepcopy(self.items)
        info, data = items[0]
        items[0] = (info, b"X" + data[1:])
        self.reject_archive(items)
        manifest = copy.deepcopy(self.manifest)
        manifest["files"][0]["sha256"] = sha(items[0][1])
        archive = make_archive(items)
        manifest["archive_sha256"] = sha(archive)
        with self.assertRaisesRegex(source.InvalidBundle, "Git blob mismatch"):
            self.verify(manifest, archive)
        manifest = copy.deepcopy(self.manifest)
        manifest["files"][0]["size"] += 1
        with self.assertRaisesRegex(source.InvalidBundle, "size mismatch"):
            self.verify(manifest)

    def test_corruption_and_resource_bounds(self):
        for archive in (b"", b"not gzip", self.archive[:-1], self.archive[:-8] + b"\0" * 8):
            manifest = copy.deepcopy(self.manifest)
            manifest["archive_sha256"] = sha(archive)
            with self.subTest(archive=archive[:8]), self.assertRaises(source.InvalidBundle):
                self.verify(manifest, archive)
        for constant, value in [("MAX_ARCHIVE", len(self.archive) - 1), ("MAX_MANIFEST", 10),
                                ("MAX_FILES", 2), ("MAX_TAR", 100), ("MAX_FILE", 3)]:
            with self.subTest(constant=constant), patch.object(source, constant, value):
                with self.assertRaises(source.InvalidBundle):
                    self.verify()
        # Actual expanded tar size exceeds the bound despite a small file total.
        with patch.object(source, "MAX_TAR", 1024):
            with self.assertRaisesRegex(source.InvalidBundle, "expanded archive"):
                self.verify()
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "input"
            path.write_bytes(b"12345")
            self.assertEqual(source.bounded_read(path, 5), b"12345")
            with self.assertRaises(source.InvalidBundle):
                source.bounded_read(path, 4)


if __name__ == "__main__":
    unittest.main()
