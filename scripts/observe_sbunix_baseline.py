"""Bounded, snapshot-only observation of the audited *prebuilt* SBUnix baseline.

Console summaries are untrusted observations, never source/build/kernel acceptance.
No VM input is sent. Nonzero exit means failed/incomplete observation or input error.
"""

import argparse
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import re
import selectors
import shutil
import stat
import subprocess
import sys
import time

KERNEL_SHA256 = 'ab0df686752f220bedb1092a74ba8c7216832447bd5a2ae42aee9aada7a8d9e7'
DISK_SHA256 = '4b1d66118d87b7925f3b8259a15531a469f174d7c65df931dd2f8bbc8203c87d'
MAX_OUTPUT = 4 * 1024 * 1024
SHELL = b'Starting /bin/sh'


def file_hash(path):
    """Reject static links/special files; caller must keep inputs quiescent."""
    if not stat.S_ISREG(path.lstat().st_mode):
        raise ValueError(f'not a regular file: {path}')
    digest = hashlib.sha256()
    with path.open('rb') as stream:
        for block in iter(lambda: stream.read(65536), b''):
            digest.update(block)
    return digest.hexdigest()


def assess(console, stop_reason):
    """Fail closed on absent, reordered, duplicate or failing summary evidence."""
    lines = console.replace(b'\r\n', b'\n').split(b'\n')
    kernels, users, shells, failures = [], [], [], []
    malformed = False
    for i, line in enumerate(lines):
        if line.startswith(b'[SELFTEST] Results:'):
            match = re.fullmatch(rb'\[SELFTEST\] Results: ([0-9]+) passed, ([0-9]+) failed', line)
            if match and all(len(v) <= 6 for v in match.groups()):
                kernels.append((i, *map(int, match.groups())))
            else:
                malformed = True
        if re.match(rb'init: [0-9]', line):
            match = re.fullmatch(rb'init: ([0-9]+)/([0-9]+) tests passed', line)
            if match and all(len(v) <= 6 for v in match.groups()):
                users.append((i, *map(int, match.groups())))
            else:
                malformed = True
        if line == SHELL and i < len(lines) - 1:
            shells.append(i)
        if (line.startswith(b'FAIL ') or
                (line.startswith(b'[SELFTEST]') and b'FAIL' in line) or
                re.match(rb"init: '.*' exited with status ", line) or
                re.match(rb'init: exec .* failed', line) or
                re.match(rb'(?:KERNEL PANICKING:|(?:kernel )?panic:)', line, re.IGNORECASE)):
            failures.append(line.decode('utf-8', errors='replace'))
    complete = (not malformed and len(kernels) == len(users) == len(shells) == 1
                and kernels[0][0] < users[0][0] < shells[0]
                and stop_reason == 'shell')
    kernel = list(kernels[0][1:]) if len(kernels) == 1 else None
    user = list(users[0][1:]) if len(users) == 1 else None
    return {'complete': complete, 'kernel_passed_failed': kernel,
            'users_passed_total': user, 'failure_lines': failures,
            'observed_tests_passed': bool(complete and not failures and
                                         kernel == [261, 0] and user == [99, 99])}


def capture(command, timeout, max_output=MAX_OUTPUT):
    """Capture bounded bytes until the first complete shell marker, then reap."""
    started = time.monotonic()
    output = bytearray()
    reason = 'exit'
    with subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                          stderr=subprocess.STDOUT) as proc:
        try:
            with selectors.DefaultSelector() as selector:
                selector.register(proc.stdout, selectors.EVENT_READ)
                while True:
                    remaining = timeout - (time.monotonic() - started)
                    if remaining <= 0:
                        reason = 'timeout'
                        break
                    if not selector.select(min(remaining, 0.1)):
                        continue
                    chunk = os.read(proc.stdout.fileno(), min(65536, max_output - len(output)))
                    if not chunk:
                        break
                    output.extend(chunk)
                    # The final partial line must never count as a shell marker.
                    if SHELL in bytes(output).replace(b'\r\n', b'\n').split(b'\n')[:-1]:
                        reason = 'shell'
                        break
                    if len(output) == max_output:
                        reason = 'output_limit'
                        break
        finally:
            exit_before_stop = proc.poll()
            if exit_before_stop is None:
                proc.terminate()
                try:
                    proc.wait(timeout=3)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    proc.wait(timeout=3)
            proc.stdout.close()
    return bytes(output), reason, exit_before_stop, time.monotonic() - started


def qemu_command(qemu, kernel, disk):
    return [qemu, '-machine', 'virt', '-bios', 'default', '-m', '128M', '-smp', '1',
            '-kernel', str(kernel), '-drive', f'file={disk},format=raw,if=none,id=hd0',
            '-device', 'virtio-blk-pci-non-transitional,drive=hd0', '-snapshot',
            '-nic', 'none', '-display', 'none', '-serial', 'stdio', '-monitor', 'none',
            '-no-reboot']


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--kernel', type=Path, required=True)
    parser.add_argument('--disk', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True, help='new directory; never overwritten')
    parser.add_argument('--qemu', default='qemu-system-riscv64')
    parser.add_argument('--timeout', type=float, default=45)
    args = parser.parse_args(argv)
    try:
        if not 0 < args.timeout <= 120:
            raise ValueError('timeout must be >0 and <=120 seconds')
        # Check before resolve() so a supplied symlink cannot disappear unnoticed.
        kernel_hash, disk_hash = file_hash(args.kernel), file_hash(args.disk)
        if (kernel_hash, disk_hash) != (KERNEL_SHA256, DISK_SHA256):
            raise ValueError('artifacts differ from the audited prebuilt baseline')
        kernel, disk = args.kernel.absolute(), args.disk.absolute()
        if ',' in str(disk):
            raise ValueError('disk path cannot contain a QEMU drive-option separator')
        qemu = shutil.which(args.qemu)
        if qemu is None:
            raise ValueError('qemu-system-riscv64 executable unavailable')
        qemu = str(Path(qemu).resolve())
        qemu_hash = file_hash(Path(qemu))
        command = qemu_command(qemu, kernel, disk)
        args.output.mkdir(mode=0o700)  # Existing directories, including links, fail.
        console, reason, exit_before_stop, elapsed = capture(command, args.timeout)
        unchanged = file_hash(kernel) == kernel_hash and file_hash(disk) == disk_hash
        assessment = assess(console, reason)
        assessment['observed_tests_passed'] &= unchanged and exit_before_stop in (None, 0)
        result = {'format': 'aegis-sbunix-prebuilt-observation-v1',
                  'time_utc': datetime.now(timezone.utc).isoformat(),
                  'command': command, 'qemu_sha256': qemu_hash,
                  'kernel_sha256': kernel_hash, 'disk_sha256': disk_hash,
                  'console_sha256': hashlib.sha256(console).hexdigest(),
                  'console_bytes': len(console), 'stop_reason': reason,
                  'exit_before_observer_stop': exit_before_stop, 'elapsed_seconds': elapsed,
                  'artifacts_unchanged': unchanged, 'assessment': assessment,
                  'source_to_binary_verified': False, 'milestone_acceptance': False}
        (args.output / 'console.log').write_bytes(console)
        (args.output / 'result.json').write_text(json.dumps(result, indent=2) + '\n')
        print(json.dumps(result, indent=2))
        return 0 if assessment['observed_tests_passed'] else 1
    except (OSError, ValueError, subprocess.SubprocessError) as exc:
        print(f'baseline observation error: {exc}', file=sys.stderr)
        return 2


if __name__ == '__main__':
    raise SystemExit(main())
