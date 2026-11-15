# Pinned supplied SBUnix source

This is a source-only preservation copy of the owner's supplied checkout, captured
on November 15, 2026. It supports Phase 1A source/toolchain acceptance. It adds no
kernel feature and does not establish a working build, target C vector acceptance,
or a passing kernel baseline. See the [source audit](../../docs/sbunix-source-audit.md).

The archive contains 323 regular files, totaling 1,297,923 source bytes:

- 202 tracked files exactly matching supplied revision
  `8aed0ebd2f921f5cbcaf95ec2a962a570f638700`, Git tree
  `37cdc192f314e2060d62f33d23f9490b0aeea04f`.
- 120 local files under `bin/`: 119 C sources and one header, including init,
  shell and the tests. The supplied repository ignores this directory; the
  revision above does **not** cover these bytes.
- The local `Makefile.local` override, also outside that revision.

[manifest.json](manifest.json) records each path, origin, mode, size and SHA-256;
tracked files also record their Git blob IDs. The compressed archive SHA-256 is
`9b7bb3b0122c44e60f8fc225a789039d365537edf37dc14084f7b1b4bdc2c020`.
The tracked MIT [LICENSE](LICENSE), copyright 2026 Kailash Anand, is preserved both
beside and inside the archive. Complete publication/dependency review remains open.

No `.git` directory, generated kernel, disk image, object, downloaded third-party
package, host toolchain or other untracked/ignored file is included. This preserves
the audited default C build inputs, not every optional language/package dependency.
Nothing in the supplied checkout was modified. All archived files have mode 0644;
USTAR ownership/names and timestamps are normalized to zero/empty for packaging.
Those container timestamps describe neither work dates nor source commit dates.
No Git dates were changed. Rebuilding binaries deterministically remains unverified.

From the Aegis root, verify without extracting or executing any source:

```sh
python3 scripts/verify_sbunix_source.py
```

The verifier checks the manifest schema, bounded decompression, archive membership,
regular file types, normalized metadata, SHA-256, tracked Git blob hashes and the
reconstructed tracked Git tree. It rejects unsafe/duplicate/missing/extra paths and
links. It trusts this repository's manifest; hashes are integrity checks, not
signatures, evidence of authorship, or authentication of the external source.
The revision-to-tree relationship was checked against the supplied Git repository
at capture; a commit object/history is not bundled. Keep the source bundle quiescent
while checking or extracting it. No concurrent-host defense is claimed.

To obtain a separate disposable source tree after verification:

```sh
python3 scripts/verify_sbunix_source.py
SBUNIX_COPY=$(mktemp -d /tmp/aegis-sbunix.XXXXXX)
tar -xzf third_party/sbunix-source/source.tar.gz -C "$SBUNIX_COPY"
```

Run any later build in that copy. The existing ABI probe can use
`-I"$SBUNIX_COPY/kernel/include"`; target linker support is still unresolved.
Do not reuse the supplied prebuilt artifacts as clean-build evidence. The observed
`oom_test` failures must still be investigated without weakening or removing tests.

Preserve this snapshot's bytes. Future source changes need a separately identified
snapshot or reviewable patch plus new evidence; never silently replace its inputs.
The offline preservation tests run through `make check` alongside existing vectors.
