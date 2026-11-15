"""Read-only identity check for a quiescent, trusted SBUnix source checkout.

The manifest is an inventory, not a source archive or build attestation. Never
executes supplied code, builds, fetches, or updates the supplied Git index.
"""

import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import stat
import subprocess
import sys


MANIFEST = Path(__file__).resolve().parents[1] / "docs" / "sbunix-source-manifest.json"
TREES = ("bin", "kernel", "libc", "rootfs", "tools")


def git(root, *args):
    env = dict(os.environ, GIT_OPTIONAL_LOCKS="0")
    return subprocess.run(
        ["git", "-c", "core.fsmonitor=false", "-C", str(root), *args],
        check=True, capture_output=True, env=env
    ).stdout


def checked_path(root, relative):
    parts = PurePosixPath(relative).parts
    if not parts or PurePosixPath(relative).is_absolute() or any(
        part in ("..", ".git") for part in parts
    ) or "/".join(parts) != relative:
        raise ValueError(f"unsafe source path: {relative!r}")
    path = root
    for part in parts[:-1]:
        path = path / part
        if not stat.S_ISDIR(path.lstat().st_mode):
            raise ValueError(f"not a real directory: {relative}")
    return path / parts[-1]


def file_identity(root, relative, origin):
    path = checked_path(root, relative)
    # NONBLOCK avoids hanging if a file was replaced with a FIFO. NOFOLLOW and
    # fstat reject leaf symlinks/devices. This is not a concurrent-host defense.
    fd = os.open(path, os.O_RDONLY | os.O_NONBLOCK | os.O_NOFOLLOW)
    with os.fdopen(fd, "rb") as source:
        info = os.fstat(source.fileno())
        if not stat.S_ISREG(info.st_mode):
            raise ValueError(f"not a regular source file: {relative}")
        # Keep the documented Python 3.10 floor (file_digest requires 3.11).
        hasher = hashlib.sha256()
        for block in iter(lambda: source.read(64 * 1024), b""):
            hasher.update(block)
        digest = hasher.hexdigest()
    return {
        "path": relative,
        "origin": origin,
        "executable": bool(info.st_mode & 0o111),
        "size": info.st_size,
        "sha256": digest,
    }


def walk(root, relative):
    path = checked_path(root, relative)
    if not stat.S_ISDIR(path.lstat().st_mode):
        raise ValueError(f"not a real directory: {relative}")
    for child in sorted(path.iterdir()):
        name = child.relative_to(root).as_posix()
        mode = child.lstat().st_mode
        if stat.S_ISDIR(mode):
            yield from walk(root, name)
        elif stat.S_ISREG(mode):
            yield name
        else:
            raise ValueError(f"unsupported source entry: {name}")


def inventory(root):
    root = Path(root).absolute()
    if not stat.S_ISDIR(root.lstat().st_mode):
        raise ValueError("source root must be a real directory")
    top = Path(os.fsdecode(git(root, "rev-parse", "--show-toplevel")).strip())
    if top.resolve() != root.resolve():
        raise ValueError("source root must be the Git checkout root")
    revision = git(root, "rev-parse", "HEAD").decode("ascii").strip()
    # Use HEAD, not the mutable index, and refuse tracked worktree/index changes.
    git(root, "diff", "--no-ext-diff", "--no-textconv", "--cached", "--exit-code", "HEAD", "--")
    git(root, "diff", "--no-ext-diff", "--no-textconv", "--exit-code", "HEAD", "--")
    tracked = set()
    for entry in git(root, "ls-tree", "-rz", "--full-tree", "HEAD").split(b"\0"):
        if not entry:
            continue
        metadata, name = entry.split(b"\t", 1)
        mode, kind, _ = metadata.split()
        if kind != b"blob" or mode not in (b"100644", b"100755"):
            raise ValueError(f"unsupported tracked entry: {os.fsdecode(name)}")
        tracked.add(os.fsdecode(name))
    paths = set(tracked)
    for tree in TREES:
        paths.update(walk(root, tree))
    override = root / "Makefile.local"
    if os.path.lexists(override):
        paths.add("Makefile.local")
    return {
        "schema_version": 1,
        "revision": revision,
        "extra_trees": list(TREES),
        "optional_file": "Makefile.local",
        "files": [file_identity(root, name, "tracked" if name in tracked else "local")
                  for name in sorted(paths)],
    }


def verify(root, expected):
    actual = inventory(root)
    if actual == expected:
        return actual
    if {k: v for k, v in actual.items() if k != "files"} != {
        k: v for k, v in expected.items() if k != "files"
    }:
        raise ValueError("source revision or inventory scope differs")
    wanted = {entry["path"]: entry for entry in expected["files"]}
    found = {entry["path"]: entry for entry in actual["files"]}
    changed = sorted(name for name in wanted.keys() | found.keys()
                     if wanted.get(name) != found.get(name))
    raise ValueError("source identity differs: " + ", ".join(changed[:10]))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    args = parser.parse_args()
    try:
        result = verify(args.root, json.loads(MANIFEST.read_text(encoding="utf-8")))
    except (OSError, ValueError, KeyError, TypeError, subprocess.CalledProcessError) as error:
        print(f"SBUnix source check failed: {error}", file=sys.stderr)
        return 1
    print(f"SBUnix source identity matched: {result['revision']}, "
          f"{len(result['files'])} files; no build or fixture acceptance implied")
    return 0


if __name__ == "__main__":
    sys.exit(main())
