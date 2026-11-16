"""Observer/parser tests only; synthetic output is never kernel test evidence."""

import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import observe_sbunix_baseline as baseline

GOOD = b'[SELFTEST] Results: 261 passed, 0 failed\ninit: 99/99 tests passed\nStarting /bin/sh\n'
BAD = (b'[SELFTEST] Results: 261 passed, 0 failed\n'
       b'FAIL  sbrk exhaustion returns -ENOMEM\nFAIL  fork exhaustion returns -ENOMEM\n'
       b"init: '/bin/oom_test' exited with status 256\n"
       b'init: 98/99 tests passed\nStarting /bin/sh\n')


class BaselineTests(unittest.TestCase):
    def test_observed_failure_and_control(self):
        result = baseline.assess(BAD, 'shell')
        self.assertTrue(result['complete'])
        self.assertFalse(result['observed_tests_passed'])
        self.assertEqual(result['kernel_passed_failed'], [261, 0])
        self.assertEqual(result['users_passed_total'], [98, 99])
        self.assertEqual(len(result['failure_lines']), 3)
        self.assertTrue(baseline.assess(GOOD.replace(b'\n', b'\r\n'), 'shell')['observed_tests_passed'])

    def test_missing_duplicate_reordered_and_malformed_summaries(self):
        lines = GOOD.splitlines(keepends=True)
        cases = [b'', GOOD[:-1], b''.join(reversed(lines))]
        for i in range(3):
            cases.extend([b''.join(lines[:i] + lines[i + 1:]), GOOD + lines[i]])
        cases.extend([GOOD.replace(b'261 passed', b'261x passed'),
                      GOOD.replace(b'99/99', b'99/99x'),
                      GOOD.replace(b'261', b'9' * 10000)])
        for console in cases:
            with self.subTest(console=console[:100]):
                self.assertFalse(baseline.assess(console, 'shell')['observed_tests_passed'])
        for reason in ['exit', 'timeout', 'output_limit']:
            self.assertFalse(baseline.assess(GOOD, reason)['observed_tests_passed'])

    def test_explicit_failures_override_success_summaries(self):
        for line in [b'FAIL  hidden failure', b'[SELFTEST] WARNING: FAILED',
                     b"init: '/bin/x' exited with status 1", b'init: exec /bin/x failed',
                     b'kernel panic: bad state', b'KERNEL PANICKING: bad state']:
            self.assertFalse(baseline.assess(line + b'\n' + GOOD, 'shell')['observed_tests_passed'])
        self.assertTrue(baseline.assess(
            b'[SELFTEST] PASS  bio: filled 32 cache slots without panic\n' + GOOD,
            'shell')['observed_tests_passed'])
        for old, new in [(b'261 passed', b'260 passed'), (b'0 failed', b'1 failed'),
                         (b'99/99', b'98/99'), (b'99/99', b'99/100'), (b'99/99', b'100/99')]:
            self.assertFalse(baseline.assess(GOOD.replace(old, new), 'shell')['observed_tests_passed'])

    def test_bounded_capture_termination_and_reaping(self):
        cases = [
            ("import os,time; os.write(1, b'Starting /bin/sh\\n'); time.sleep(10)", 2, 1024, 'shell'),
            ("import os,time; os.write(1, b'Starting /bin/sh'); time.sleep(10)", .1, 1024, 'timeout'),
            ("import time; time.sleep(10)", .1, 1024, 'timeout'),
            ("import os; os.write(1, b'x'*4096)", 2, 128, 'output_limit'),
            ("print('incomplete boot')", 2, 1024, 'exit'),
        ]
        for code, timeout, limit, reason in cases:
            with self.subTest(reason=reason, code=code):
                data, actual, _, elapsed = baseline.capture([sys.executable, '-c', code], timeout, limit)
                self.assertEqual(actual, reason)
                self.assertLessEqual(len(data), limit)
                self.assertLess(elapsed, 5)
        # Exercise escalation when an observed process ignores SIGTERM.
        code = "import signal,os,time; signal.signal(signal.SIGTERM, signal.SIG_IGN); os.write(1,b'Starting /bin/sh\\n'); time.sleep(10)"
        data, reason, _, elapsed = baseline.capture([sys.executable, '-c', code], 2)
        self.assertEqual(reason, 'shell')
        self.assertLess(elapsed, 5)

    def test_snapshot_command_has_no_input_network_or_monitor(self):
        cmd = baseline.qemu_command('/qemu', Path('/kernel'), Path('/disk image'))
        self.assertIn('-snapshot', cmd)
        self.assertEqual(cmd[cmd.index('-nic') + 1], 'none')
        self.assertEqual(cmd[cmd.index('-monitor') + 1], 'none')
        self.assertEqual(cmd[cmd.index('-m') + 1], '128M')
        self.assertIn('file=/disk image,format=raw,if=none,id=hd0', cmd)

    def test_hash_rejects_symlinks_and_special_files(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / 'file').write_bytes(b'unchanged')
            self.assertEqual(baseline.file_hash(root / 'file'), hashlib.sha256(b'unchanged').hexdigest())
            (root / 'link').symlink_to(root / 'file')
            for path in [root, root / 'link']:
                with self.assertRaises(ValueError):
                    baseline.file_hash(path)

    def test_cli_rejects_unpinned_artifacts_without_output(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / 'input').write_bytes(b'wrong prebuilt')
            out = root / 'output'
            proc = subprocess.run([sys.executable, str(Path(baseline.__file__)), '--kernel',
                                   str(root / 'input'), '--disk', str(root / 'input'),
                                   '--output', str(out)], capture_output=True)
            self.assertEqual(proc.returncode, 2)
            self.assertIn(b'artifacts differ', proc.stderr)
            self.assertFalse(out.exists())

    def test_cli_result_is_observation_only_and_never_overwrites(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            out = root / 'output'
            args = ['--kernel', str(root / 'kernel'), '--disk', str(root / 'disk'), '--output', str(out)]
            hashes = [baseline.KERNEL_SHA256, baseline.DISK_SHA256, 'qemu-hash',
                      baseline.KERNEL_SHA256, baseline.DISK_SHA256]
            with patch.object(baseline, 'file_hash', side_effect=hashes), \
                    patch.object(baseline.shutil, 'which', return_value=sys.executable), \
                    patch.object(baseline, 'capture', return_value=(BAD, 'shell', None, 1)), \
                    patch('builtins.print'):
                self.assertEqual(baseline.main(args), 1)
            result = json.loads((out / 'result.json').read_text())
            self.assertFalse(result['milestone_acceptance'])
            self.assertFalse(result['source_to_binary_verified'])
            self.assertTrue(result['artifacts_unchanged'])
            self.assertEqual((out / 'console.log').read_bytes(), BAD)
            self.assertEqual(result['console_sha256'], hashlib.sha256(BAD).hexdigest())
            before = (out / 'result.json').read_bytes()
            with patch.object(baseline, 'file_hash', side_effect=hashes[:3]), \
                    patch.object(baseline.shutil, 'which', return_value=sys.executable), \
                    patch.object(baseline, 'capture') as capture, patch('builtins.print'):
                self.assertEqual(baseline.main(args), 2)
                capture.assert_not_called()
            self.assertEqual((out / 'result.json').read_bytes(), before)


    def test_result_rejects_input_mutation_and_early_nonzero_exit(self):
        for changed, exit_code, expected in [(False, None, 0), (True, None, 1), (False, 7, 1)]:
            with self.subTest(changed=changed, exit_code=exit_code), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                hashes = [baseline.KERNEL_SHA256, baseline.DISK_SHA256, 'qemu-hash',
                          'changed' if changed else baseline.KERNEL_SHA256, baseline.DISK_SHA256]
                with patch.object(baseline, 'file_hash', side_effect=hashes), \
                        patch.object(baseline.shutil, 'which', return_value=sys.executable), \
                        patch.object(baseline, 'capture', return_value=(GOOD, 'shell', exit_code, 1)), \
                        patch('builtins.print'):
                    self.assertEqual(baseline.main(['--kernel', str(root / 'kernel'), '--disk',
                                                   str(root / 'disk'), '--output', str(root / 'out')]), expected)
                result = json.loads((root / 'out/result.json').read_text())
                self.assertEqual(result['artifacts_unchanged'], not changed)
                self.assertFalse(result['milestone_acceptance'])


if __name__ == '__main__':
    unittest.main()
