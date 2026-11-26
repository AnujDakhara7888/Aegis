"""Independent C frame checks on host; no SBUnix or complete-run acceptance."""
import copy
import hashlib
import json
import os
from pathlib import Path
import shlex
import struct
import subprocess
import tempfile
import unittest

from test_segment_vectors import crc32c, header_bytes, record_bytes


ROOT = Path(__file__).resolve().parents[1]
MAX_CANONICAL = 128 * 1024
MAX_FRAME = MAX_CANONICAL + 40


def checksum(prefix):
    return prefix + struct.pack(">I", crc32c(prefix))


class SegmentV2C(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temp = tempfile.TemporaryDirectory(prefix="aegis-c-segment-")
        cls.addClassCleanup(cls.temp.cleanup)
        cls.binary = Path(cls.temp.name) / "segment-v2"
        command = shlex.split(os.environ.get("CC", "cc"))
        command += ["-std=c11", "-Wall", "-Wextra", "-Werror", "-pedantic", "-O2"]
        command += shlex.split(os.environ.get("AEGIS_C_TEST_FLAGS", ""))
        command += [str(ROOT / "scripts/c" / name) for name in
                    ("event_v2.c", "segment_v2.c", "segment_v2_host.c")]
        command += ["-o", str(cls.binary)]
        subprocess.run(command, check=True, capture_output=True, timeout=30)
        paths = sorted((ROOT / "testdata/segment-v2").glob("*.json"))
        if len(paths) != 3:
            raise AssertionError("three permanent fixtures required")
        cls.segments = [s for p in paths for s in json.loads(p.read_bytes())["segments"]]

    def run_wire(self, wire):
        return subprocess.run([str(self.binary)], input=wire, capture_output=True,
                              check=False, timeout=20)

    def check_many(self, cases):
        wire = b"".join(kind.encode("ascii") + struct.pack(">I", len(data)) + data
                        for kind, data, _ in cases)
        result = self.run_wire(wire)
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual([expected for _, _, expected in cases],
                         result.stdout.decode("ascii").splitlines())

    def frames(self):
        for segment in self.segments:
            yield "H", bytes.fromhex(segment["header_hex"]), None
            image = bytes.fromhex(segment["segment_hex"])
            for record in segment["records"]:
                start = record["offset"]
                yield "R", image[start:start + record["length"]], record["event_hash"]

    @staticmethod
    def ok(data, digest=None):
        return f"OK {len(data)}" + (" " + digest if digest else "")

    def test_permanent_frame_bytes_and_consumption(self):
        cases = []
        for kind, data, digest in self.frames():
            expected = self.ok(data, digest)
            cases.extend((kind, data + suffix, expected)
                         for suffix in (b"", b"\xff", data, b"partial-next-frame"))
        # Header consumption from actual complete segments, not re-encoded headers.
        for segment in self.segments:
            data = bytes.fromhex(segment["header_hex"])
            cases.append(("H", bytes.fromhex(segment["segment_hex"]), self.ok(data)))
        self.check_many(cases)

    def test_every_permanent_frame_truncation(self):
        self.check_many([(kind, data[:cut], "TRUNCATED")
                         for kind, data, _ in self.frames() for cut in range(len(data))])

    def test_every_frame_bit_change_fails(self):
        # This includes every CRC and stored-hash bit, not only payload bytes.
        cases = []
        for kind, data, _ in self.frames():
            for offset in range(len(data)):
                for bit in range(8):
                    changed = data[:offset] + bytes([data[offset] ^ (1 << bit)]) + data[offset+1:]
                    # A larger valid framing length requests more bytes; a smaller
                    # length describes a complete but corrupt frame.
                    if kind == "R" and offset < 4:
                        body = struct.unpack_from(">I", changed)[0]
                        expected = ("TRUNCATED" if 32 <= body <= MAX_CANONICAL + 32
                                    and body + 8 > len(changed) else "INVALID")
                    elif kind == "H" and 18 <= offset < 22:
                        run_size = struct.unpack_from(">I", changed, 18)[0]
                        expected = ("TRUNCATED" if 1 <= run_size <= 128
                                    and run_size + 78 > len(changed) else "INVALID")
                    else:
                        expected = "INVALID"
                    cases.append((kind, changed, expected))
        self.check_many(cases)

    def test_header_id_counter_and_metadata_boundaries(self):
        base = self.segments[0]["header"]
        cases = []
        for value in ("A", "0", "a_b-Z9", "z" * 128, "", "a" * 129,
                      "_bad", "-bad", "a.b", "é", "a\0"):
            h = dict(base, run_id=value)
            data = header_bytes(h)
            valid = value in ("A", "0", "a_b-Z9", "z" * 128)
            cases.append(("H", data, self.ok(data) if valid else "INVALID"))
        for segment_number in (0, 1, (1 << 32) - 1):
            for first in (0, 1, (1 << 64) - 1):
                for created in (-(1 << 63), -1, 0, (1 << 63) - 1):
                    h = dict(base, segment_number=segment_number,
                             first_recorder_sequence=first, created_at_unix_nano=created,
                             previous_event_hash="ff" * 32)
                    data = header_bytes(h)
                    cases.append(("H", data, self.ok(data) if segment_number and first else "INVALID"))
        # Prove a forged CRC cannot make arbitrary ID bytes canonical.
        data = header_bytes(dict(base, run_id="a"))
        for byte in (0, 0x7f, 0x80, 0xff):
            cases.append(("H", checksum(data[:22] + bytes([byte]) + data[23:-4]), "INVALID"))
        self.check_many(cases)

    def test_header_prefix_failure_precedence(self):
        data = bytes.fromhex(self.segments[0]["header_hex"])
        cases = []
        for prefix in (b"X" + data[1:22], data[:16] + b"\0\x01" + data[18:22],
                       data[:18] + b"\0" * 4, data[:18] + b"\xff" * 4):
            cases += [("H", prefix[:21], "TRUNCATED"), ("H", prefix, "INVALID")]
        self.check_many(cases)

    def test_record_lengths_and_exact_bound(self):
        cases = []
        for body in (0, 1, 31, 32, 33, MAX_CANONICAL + 32, MAX_CANONICAL + 33, (1 << 32) - 1):
            prefix = struct.pack(">I", body)
            valid_length = 32 <= body <= MAX_CANONICAL + 32
            cases.append(("R", prefix, "TRUNCATED" if valid_length else "INVALID"))
            if valid_length:
                data = checksum(prefix + b"\0" * body)
                cases += [("R", data[:-1], "TRUNCATED"), ("R", data, "INVALID")]
        self.check_many(cases)

    def test_repaired_checksums_cannot_hide_bad_event_or_hash(self):
        cases = []
        for kind, data, _ in self.frames():
            if kind != "R":
                continue
            # Change canonical domain and stored hash separately, repairing CRC.
            for offset in (4, len(data) - 36):
                prefix = data[:offset] + bytes([data[offset] ^ 1]) + data[offset+1:-4]
                cases.append(("R", checksum(prefix), "INVALID"))
            # Add trailing bytes inside canonical data, with matching new hash/CRC.
            encoded = data[4:-36] + b"\0"
            hashed = hashlib.sha256(b"AEGIS-EVENT-HASH-V2" + encoded).digest()
            cases.append(("R", checksum(struct.pack(">I", len(encoded) + 32) + encoded + hashed), "INVALID"))
        self.check_many(cases)

    def test_frame_success_does_not_verify_history(self):
        # Valid standalone frames can contradict their segment header and history.
        logical = copy.deepcopy(next(s["records"][0]["event"] for s in self.segments if s["records"]))
        logical.update(run_id="other-run", recorder_sequence=(1 << 64) - 1,
                       previous_event_hash="ff" * 32, parent_event_id="missing-parent")
        data, digest = record_bytes(logical)
        self.check_many([("R", data, self.ok(data, digest))])

    def test_generated_hash_padding_and_attribute_boundaries(self):
        logical = next(s["records"][0]["event"] for s in self.segments if s["records"])
        cases = []
        for length in list(range(128)) + [4096, 4097]:
            event = copy.deepcopy(logical)
            event["attributes"] = {"padding": "p" * length}
            data, digest = record_bytes(event)
            cases.append(("R", data, self.ok(data, digest) if length <= 4096 else "INVALID"))
        self.check_many(cases)

    def test_host_protocol_errors(self):
        self.assertEqual(0, self.run_wire(b"").returncode)
        for wire in (b"X", b"H", b"R\0\0\0", b"H" + struct.pack(">I", 3) + b"ab",
                     b"R" + struct.pack(">I", MAX_FRAME + 2), b"H" + b"\xff" * 4):
            result = self.run_wire(wire)
            self.assertEqual(2, result.returncode, result.stderr)
            self.assertEqual(b"", result.stdout)


if __name__ == "__main__":
    unittest.main()
