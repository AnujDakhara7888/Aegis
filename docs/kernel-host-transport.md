# Kernel-host transport decision gate

Status: source inspected on 2026-11-13; transport unaccepted. No transport is selected.

The [supplied SBUnix source](sbunix-source-audit.md) has a shared console UART,
virtio-blk driver and QEMU device configuration, but no dedicated audit channel
or privileged audit reader was found. Userspace and kernel logs share UART TX;
console delimiters or checksums alone cannot authenticate a kernel event.
Single-user UID/GID stubs cannot identify a privileged reader. UART reservation,
virtio-console and other mechanisms still require implemented access controls
and acceptance evidence, after Phase 1A completes and pushes.

Selection order after source inspection:

1. an existing dedicated binary host channel;
2. an existing UART path that can be reserved and framed independently of logs;
3. a privileged reader syscall/device feeding an existing host-visible channel;
4. the smallest new device path supported by current drivers.

The source review must cite process creation/teardown, syscall dispatch, user-copy
helpers, scheduler accounting, page allocation, filesystem checks, console/device
drivers, QEMU launch flags, and tests before an ADR changes from proposed to
accepted.

## Source-independent frame requirements

A byte-stream transport needs a versioned envelope containing:

- fixed magic and transport version;
- message type and bounded payload length;
- run-binding identifier;
- kernel sequence number;
- canonical kernel-event payload;
- CRC32C or another explicitly selected framing checksum.

The reader rejects unknown versions, oversized frames, invalid checksums, sequence
regressions, and malformed payloads. It reports gaps and duplicates rather than
silently hiding them. A checksum protects framing integrity; it does not authenticate
an untrusted producer. Trust comes from the privileged channel and deployment.

The first accepted transport must carry one real kernel denial from an SBUnix user
process into the Go recorder under an automated QEMU test. If that cannot be done,
kernel work stops and the host-only fallback remains explicitly simulated.
