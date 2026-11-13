# ADR 0008: Kernel-host transport selection

Status: proposed; source inspected 2026-11-13, transport acceptance unfinished.

## Decision gate

Do not select UART, virtio-console, or a new device until the actual SBUnix source,
QEMU configuration, and tests are inspected. Prefer an existing dedicated binary
channel, then a reservable framed UART, then the smallest source-supported privileged
reader path. Frames must be bounded, checksummed, versioned, sequence-numbered, and
bound to an Aegis run.

## Consequence

No host-generated fixture may be described as a kernel event. This ADR becomes
accepted only with cited source paths and an automated end-to-end denial test.

## Supplied-source findings — 2026-11-13

The [source intake](../sbunix-source-audit.md) cites actual process/syscall/device/
QEMU/test paths at `8aed0ebd2f921f5cbcaf95ec2a962a570f638700`, distinguishing ignored
userspace inputs. Shared console TX allows userspace to forge framed bytes; the
terminal RX ring is not an audit ring, and no dedicated audit channel or privileged
reader was found. A virtio-blk driver does not establish virtio-console support.
No transport is selected or accepted by this review. Preserve this gate until
Phase 1A completes/pushes and a genuine denial path with enforced channel ownership
passes automated target tests. Compile-only ABI checks and a failing, unverified
prebuilt baseline are insufficient.
