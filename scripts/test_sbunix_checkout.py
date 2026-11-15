"""Read-only checkout drift checks; no installed SBUnix sources are modified."""

import copy
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

from check_sbunix_source import TREES, inventory, verify


class CheckoutIdentity(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="aegis-checkout-")
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        for name in TREES:
            (self.root / name).mkdir()
        self.put(".gitignore", "/bin/\n/build/\nMakefile.local\n")
        self.put("Makefile", "all:\n\tfalse\n")
        self.put("kernel/main.c", "int kernel;\n")
        self.git("init", "-q")
        self.git("add", ".")
        self.commit("source identity fixture")
        self.put("bin/init/main.c", "int init;\n")
        self.put("bin/init/data", "\x00payload\n")
        self.put("Makefile.local", "CFLAGS += -Werror\n")
        self.expected = inventory(self.root)

    def put(self, name, content):
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")

    def git(self, *args):
        return subprocess.run(["git", "-C", str(self.root), *args], check=True,
                              capture_output=True).stdout

    def commit(self, message):
        self.git("-c", "user.name=Inventory Test", "-c", "user.email=test@example.invalid",
                 "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-qm", message)

    def test_identity_and_no_writes(self):
        def snapshot():
            return {p.relative_to(self.root).as_posix():
                    (p.read_bytes(), p.stat().st_mode, p.stat().st_mtime_ns)
                    for p in self.root.rglob("*") if p.is_file()}
        before = snapshot()
        self.assertEqual(self.expected, verify(self.root, self.expected))
        self.assertEqual(before, snapshot())
        entries = {e["path"]: e for e in self.expected["files"]}
        self.assertEqual("tracked", entries["kernel/main.c"]["origin"])
        self.assertEqual("local", entries["bin/init/main.c"]["origin"])
        self.assertIn("bin/init/data", entries)

    def test_local_input_changes(self):
        for name in ("bin/init/main.c", "bin/init/data", "Makefile.local"):
            with self.subTest(name=name):
                path = self.root / name
                content = path.read_bytes()
                path.write_bytes(content + b"changed")
                with self.assertRaisesRegex(ValueError, name):
                    verify(self.root, self.expected)
                path.write_bytes(content)

    def test_missing_extra_renamed_and_executable(self):
        path = self.root / "bin/init/main.c"
        path.rename(path.with_name("renamed.c"))
        with self.assertRaisesRegex(ValueError, "main.c.*renamed.c"):
            verify(self.root, self.expected)
        path.with_name("renamed.c").rename(path)
        path.chmod(0o755)
        with self.assertRaisesRegex(ValueError, "main.c"):
            verify(self.root, self.expected)
        path.chmod(0o644)
        self.put("kernel/new.c", "int untracked;\n")
        with self.assertRaisesRegex(ValueError, "kernel/new.c"):
            verify(self.root, self.expected)
        (self.root / "kernel/new.c").unlink()
        (self.root / "Makefile.local").unlink()
        with self.assertRaisesRegex(ValueError, "Makefile.local"):
            verify(self.root, self.expected)

    def test_tracked_and_index_changes(self):
        self.put("kernel/main.c", "changed\n")
        with self.assertRaises(subprocess.CalledProcessError):
            verify(self.root, self.expected)
        self.git("add", "kernel/main.c")
        with self.assertRaises(subprocess.CalledProcessError):
            verify(self.root, self.expected)
        # A staged edit can be hidden by reverting only the worktree to HEAD.
        self.put("kernel/main.c", "int kernel;\n")
        with self.assertRaises(subprocess.CalledProcessError):
            verify(self.root, self.expected)

    def test_revision_drift(self):
        self.commit("new revision")
        with self.assertRaisesRegex(ValueError, "revision"):
            verify(self.root, self.expected)

    def test_leaf_parent_symlinks_and_fifo(self):
        path = self.root / "bin/init/main.c"
        path.unlink()
        path.symlink_to(self.root / "kernel/main.c")
        with self.assertRaisesRegex(ValueError, "unsupported source entry"):
            verify(self.root, self.expected)
        path.unlink()
        os.mkfifo(path)
        with self.assertRaisesRegex(ValueError, "unsupported source entry"):
            verify(self.root, self.expected)
        path.unlink()
        (self.root / "bin/init/data").unlink()
        path.parent.rmdir()
        path.parent.symlink_to(self.root / "kernel", target_is_directory=True)
        with self.assertRaisesRegex(ValueError, "unsupported source entry"):
            verify(self.root, self.expected)

    def test_exclusions_wrong_root_and_manifest_changes(self):
        self.put("build/kernel.elf", "unverified prebuilt")
        self.assertEqual(self.expected, verify(self.root, self.expected))
        with self.assertRaisesRegex(ValueError, "checkout root"):
            inventory(self.root / "kernel")
        for mutate in (lambda m: m.update(schema_version=2),
                       lambda m: m["files"].pop(),
                       lambda m: m["files"].append(copy.deepcopy(m["files"][0]))):
            expected = copy.deepcopy(self.expected)
            mutate(expected)
            with self.assertRaises(ValueError):
                verify(self.root, expected)


if __name__ == "__main__":
    unittest.main()
