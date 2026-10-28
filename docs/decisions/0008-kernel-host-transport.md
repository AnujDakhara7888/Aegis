# ADR 0008: Kernel-host transport selection

Status: proposed; blocked on SBUnix source.

## Decision gate

Do not select UART, virtio-console, or a new device until the actual SBUnix source,
QEMU configuration, and tests are inspected. Prefer an existing dedicated binary
channel, then a reservable framed UART, then the smallest source-supported privileged
reader path. Frames must be bounded, checksummed, versioned, sequence-numbered, and
bound to an Aegis run.

## Consequence

No host-generated fixture may be described as a kernel event. This ADR becomes
accepted only with cited source paths and an automated end-to-end denial test.
