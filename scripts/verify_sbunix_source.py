"""Read-only validation of the pinned, source-only SBUnix bundle.

The manifest is trusted repository input, not a signature or proof of provenance.
No bundled code is executed and no files are extracted.
"""

import argparse
import gzip
import hashlib
import io
import json
from pathlib import Path
import re
import tarfile
import zlib


DEFAULT_BUNDLE = Path(__file__).resolve().parents[1] / "third_party/sbunix-source"
MAX_ARCHIVE = 4 * 1024 * 1024
MAX_TAR = 8 * 1024 * 1024
MAX_FILE = 1024 * 1024
MAX_FILES = 1024
MAX_MANIFEST = 512 * 1024
FORMAT = "aegis-sbunix-source-bundle-v1"


class InvalidBundle(ValueError):
    pass


def require(condition, message):
    if not condition:
        raise InvalidBundle(message)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def git_blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()


def tracked_tree(files):
    """Reconstruct the Git tree ID from the tracked paths, modes and blobs."""
    root = {}
    for entry in files:
        if entry["origin"] != "tracked":
            continue
        tree = root
        parts = entry["path"].split("/")
        for part in parts[:-1]:
            tree = tree.setdefault(part, {})
        tree[parts[-1]] = (entry["mode"], bytes.fromhex(entry["git_blob"]))

    def encode(tree):
        payload = bytearray()
        for name in sorted(tree, key=lambda n: n + ("/" if isinstance(tree[n], dict) else "")):
            value = tree[name]
            mode, oid = ("40000", encode(value)) if isinstance(value, dict) else value
            payload.extend(mode.encode() + b" " + name.encode() + b"\0" + oid)
        return hashlib.sha1(b"tree " + str(len(payload)).encode() + b"\0" + payload).digest()

    return encode(root).hex()


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "duplicate manifest key")
        result[key] = value
    return result


def valid_hex(value, length):
    return isinstance(value, str) and re.fullmatch(r"[0-9a-f]{%d}" % length, value)


def valid_path(value):
    # Deliberately narrower than all possible Unix names. No links or directory
    # entries are needed by this snapshot; parent directories are implicit.
    return (isinstance(value, str) and len(value) <= 240
            and all(re.fullmatch(r"[A-Za-z0-9_.-]+", part) and part not in (".", "..", ".git")
                    for part in value.split("/")))


def bounded_read(path, limit):
    with path.open("rb") as stream:
        data = stream.read(limit + 1)
    require(len(data) <= limit, "bundle input exceeds size limit")
    return data


def verify_bytes(manifest_bytes, archive):
    """Return validated metadata, or raise; do not return partial file data."""
    require(len(manifest_bytes) <= MAX_MANIFEST, "manifest exceeds size limit")
    require(len(archive) <= MAX_ARCHIVE, "archive exceeds size limit")
    try:
        manifest = json.loads(manifest_bytes, object_pairs_hook=unique_object)
        require(isinstance(manifest, dict), "manifest must be an object")
        require(set(manifest) == {"format", "source_revision", "source_tree", "archive_sha256", "files"},
                "unexpected manifest fields")
        require(manifest["format"] == FORMAT, "unsupported bundle format")
        require(valid_hex(manifest["source_revision"], 40)
                and valid_hex(manifest["source_tree"], 40), "invalid source identity")
        require(valid_hex(manifest["archive_sha256"], 64)
                and digest(archive) == manifest["archive_sha256"], "archive digest mismatch")
        files = manifest["files"]
        require(isinstance(files, list) and 0 < len(files) <= MAX_FILES, "invalid file count")
        expected = {}
        total = 0
        for entry in files:
            require(isinstance(entry, dict), "invalid file entry")
            origin = entry.get("origin")
            require(origin in ("tracked", "local"), "invalid file origin")
            keys = {"path", "origin", "mode", "size", "sha256"}
            if origin == "tracked":
                keys.add("git_blob")
                require(valid_hex(entry.get("git_blob"), 40), "invalid Git blob identity")
            require(set(entry) == keys, "unexpected file fields")
            name = entry["path"]
            require(valid_path(name), "unsafe source path")
            require(name not in expected, "duplicate source path")
            require(entry["mode"] in ("100644", "100755"), "unsupported file mode")
            require(type(entry["size"]) is int and 0 <= entry["size"] <= MAX_FILE, "invalid file size")
            require(valid_hex(entry["sha256"], 64), "invalid file digest")
            expected[name] = entry
            total += entry["size"]
        require(list(expected) == sorted(expected), "unsorted source paths")
        require(total <= MAX_TAR, "source data exceeds size limit")
        require("LICENSE" in expected and expected["LICENSE"]["origin"] == "tracked", "missing source license")
        for name in expected:
            parts = name.split("/")
            require(all("/".join(parts[:i]) not in expected for i in range(1, len(parts))),
                    "file is also a parent directory")
        require(tracked_tree(files) == manifest["source_tree"], "Git tree mismatch")

        # Decompress with a hard bound before tarfile can read attacker-selected
        # sizes. A gzip CRC/trailer failure is fatal; never use extractall here.
        with gzip.GzipFile(fileobj=io.BytesIO(archive), mode="rb") as compressed:
            tar_bytes = compressed.read(MAX_TAR + 1)
        require(len(tar_bytes) <= MAX_TAR, "expanded archive exceeds size limit")
        seen = []
        with tarfile.open(fileobj=io.BytesIO(tar_bytes), mode="r:") as tar:
            for member in tar:
                require(member.name in expected and member.name not in seen, "unexpected or duplicate archive path")
                entry = expected[member.name]
                require(member.type == tarfile.REGTYPE and not member.pax_headers
                        and not member.linkname, "unsupported archive member")
                require(member.size == entry["size"], "source size mismatch")
                mode = 0o755 if entry["mode"] == "100755" else 0o644
                require(member.mode == mode and member.uid == member.gid == member.mtime == 0
                        and member.uname == member.gname == "", "unexpected archive metadata")
                with tar.extractfile(member) as stream:
                    data = stream.read(MAX_FILE + 1)
                require(len(data) == member.size and digest(data) == entry["sha256"], "source digest mismatch")
                if entry["origin"] == "tracked":
                    require(git_blob(data) == entry["git_blob"], "Git blob mismatch")
                seen.append(member.name)
        require(seen == list(expected), "missing or unordered archive files")
        return manifest
    except (UnicodeError, json.JSONDecodeError, OSError, EOFError, tarfile.TarError, zlib.error) as exc:
        raise InvalidBundle("unreadable source bundle") from exc


def verify_bundle(directory=DEFAULT_BUNDLE):
    return verify_bytes(bounded_read(directory / "manifest.json", MAX_MANIFEST),
                        bounded_read(directory / "source.tar.gz", MAX_ARCHIVE))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", nargs="?", type=Path, default=DEFAULT_BUNDLE)
    args = parser.parse_args()
    try:
        manifest = verify_bundle(args.directory)
    except (InvalidBundle, OSError) as exc:
        parser.exit(1, f"source bundle rejected: {exc}\n")
    files = manifest["files"]
    local = sum(entry["origin"] == "local" for entry in files)
    print(f"Verified {len(files)} source files ({local} local inputs); revision {manifest['source_revision']}")


if __name__ == "__main__":
    main()
