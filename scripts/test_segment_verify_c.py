"""Host-only independent C whole-segment checks; never target/run acceptance."""
import copy
import json
import os
from pathlib import Path
import shlex
import struct
import subprocess
import tempfile
import unittest

from test_segment_vectors import header_bytes, record_bytes


ROOT = Path(__file__).resolve().parents[1]
MAX_BYTES = 16 * 1024 * 1024
MAX_RECORDS = 10000
U64_MAX = (1 << 64) - 1


class SegmentVerifyC(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temp = tempfile.TemporaryDirectory(prefix="aegis-c-whole-segment-")
        cls.addClassCleanup(cls.temp.cleanup)
        cls.binary = Path(cls.temp.name) / "segment-verify"
        command = shlex.split(os.environ.get("CC", "cc"))
        command += ["-std=c11", "-Wall", "-Wextra", "-Werror", "-pedantic", "-O2"]
        command += shlex.split(os.environ.get("AEGIS_C_TEST_FLAGS", ""))
        command += [str(ROOT / "scripts/c" / name) for name in
                    ("event_v2.c", "segment_v2.c", "segment_verify_host.c")]
        command += ["-o", str(cls.binary)]
        subprocess.run(command, check=True, capture_output=True, timeout=30)
        paths = sorted((ROOT / "testdata/segment-v2").glob("*.json"))
        if len(paths) != 3:
            raise AssertionError("three permanent fixtures required")
        cls.segments = [s for p in paths for s in json.loads(p.read_bytes())["segments"]]
        cls.header = copy.deepcopy(cls.segments[0]["header"])
        cls.base = copy.deepcopy(next(s["records"][0]["event"]
                                     for s in cls.segments if s["records"]))

    def run_wire(self, wire):
        return subprocess.run([str(self.binary)], input=wire, capture_output=True,
                              check=False, timeout=30)

    def check_many(self, cases):
        # Each case checks input preservation and zero error outputs inside C.
        wire = b"".join(struct.pack(">II", cap, len(data)) + data
                        for data, cap, _ in cases)
        result = self.run_wire(wire)
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual([expected for _, _, expected in cases],
                         result.stdout.decode("ascii").splitlines())

    def event(self, n, **changes):
        value = copy.deepcopy(self.base)
        value.update(event_id=f"e{n:05}", recorder_sequence=n, source_sequence=n)
        value.update(changes)
        return value

    def image(self, events, header=None, relink=True):
        header = self.header if header is None else header
        parts = [header_bytes(header)]
        terminal = header["previous_event_hash"]
        count = 0
        for event in events:
            event = copy.deepcopy(event)
            if relink:
                event["previous_event_hash"] = terminal
            record, terminal = record_bytes(event)
            parts.append(record)
            count += 1
        return b"".join(parts), f"OK {count} {terminal}"

    def test_permanent_segments_and_empty_anchors(self):
        cases = []
        for s in self.segments:
            terminal = (s["records"][-1]["event_hash"] if s["records"]
                        else s["header"]["previous_event_hash"])
            cases.append((bytes.fromhex(s["segment_hex"]), MAX_RECORDS,
                          f"OK {len(s['records'])} {terminal}"))
            # A header alone is a valid standalone segment with its own anchor.
            cases.append((bytes.fromhex(s["header_hex"]), 0,
                          "OK 0 " + s["header"]["previous_event_hash"]))
        self.check_many(cases)

    def test_every_fixture_cut_and_valid_suffix_deletion(self):
        cases = []
        for s in self.segments:
            data = bytes.fromhex(s["segment_hex"])
            boundaries = {len(bytes.fromhex(s["header_hex"])):
                          "OK 0 " + s["header"]["previous_event_hash"]}
            for n, r in enumerate(s["records"], 1):
                boundaries[r["offset"] + r["length"]] = f"OK {n} {r['event_hash']}"
            cases += [(data[:cut], MAX_RECORDS, boundaries.get(cut, "TRUNCATED"))
                      for cut in range(len(data) + 1)]
        self.check_many(cases)

    def test_rehashed_history_failures_and_partial_suffixes(self):
        cases = []
        histories = [
            [self.event(1, run_id="other")],
            [self.event(2)],
            [self.event(1), self.event(3)],
            [self.event(1), self.event(1, recorder_sequence=2, source_sequence=2)],
            [self.event(1), self.event(2, source_sequence=1)],
            [self.event(1), self.event(2, source_sequence=3)],
            [self.event(1, source_sequence=U64_MAX), self.event(2)],
            [self.event(1), self.event(2, source="TOOL"), self.event(3, source_sequence=3)],
        ]
        for events in histories:
            data, _ = self.image(events)
            cases += [(data + suffix, MAX_RECORDS, "INVALID") for suffix in (b"", b"\0")]
        # Matching hashes/checksums cannot conceal a wrong predecessor.
        first = self.event(1, previous_event_hash="ff" * 32)
        data, _ = self.image([first], relink=False)
        cases.append((data, MAX_RECORDS, "INVALID"))
        first = self.event(1)
        _, hashed = record_bytes(first)
        second = self.event(2, previous_event_hash="ff" * 32)
        self.assertNotEqual(hashed, second["previous_event_hash"])
        data, _ = self.image([first, second], relink=False)
        cases.append((data, MAX_RECORDS, "INVALID"))
        self.check_many(cases)

    def test_interleaved_source_lifetimes_and_arbitrary_initial_sequence(self):
        cases = []
        histories = [
            [self.event(1, source_sequence=42), self.event(2, source_sequence=43)],
            [self.event(1), self.event(2, source="TOOL", source_sequence=87),
             self.event(3, source_sequence=2),
             self.event(4, source="TOOL", source_sequence=88)],
            [self.event(1), self.event(2, source_instance_id="new", source_sequence=1),
             self.event(3, source_sequence=2)],
            # Embedded NUL is valid UTF-8; source lifetime comparison is bytewise.
            [self.event(1, source_instance_id="x\0a"),
             self.event(2, source_instance_id="x\0b", source_sequence=17),
             self.event(3, source_instance_id="x\0a", source_sequence=2)],
            [self.event(1, source_instance_id="é" * 128),
             self.event(2, source_instance_id="é" * 128)],
        ]
        for events in histories:
            data, expected = self.image(events)
            cases.append((data, MAX_RECORDS, expected))
        self.check_many(cases)

    def test_counter_exhaustion_without_wrap(self):
        header = dict(self.header, first_recorder_sequence=U64_MAX)
        first = self.event(1, recorder_sequence=U64_MAX, source_sequence=U64_MAX)
        data, expected = self.image([first], header)
        bad, _ = self.image([first, self.event(2)], header)
        self.check_many([(data, 1, expected), (bad, 2, "INVALID"),
                         (data + b"\0", 2, "INVALID")])

    def test_caller_capacity_and_reused_scratch(self):
        data, expected = self.image([self.event(1), self.event(2), self.event(3)])
        empty, empty_ok = self.image([])
        # Same process reuses scratch from failed and successful previous calls.
        self.check_many([(data, n, "INVALID") for n in (0, 1, 2)] +
                        [(data, 3, expected), (empty, 0, empty_ok),
                         (data, MAX_RECORDS, expected), (data, 1, "INVALID")])

    def test_frame_corruption_and_trailing_bytes(self):
        data, _ = self.image([self.event(1), self.event(2)])
        header_size = len(header_bytes(self.header))
        changed_header = bytes([data[0] ^ 1]) + data[1:]
        bad_early_record = data[:header_size + 5] + bytes([data[header_size + 5] ^ 1]) + data[header_size + 6:]
        changed_final_crc = data[:-1] + bytes([data[-1] ^ 1])
        # Earlier complete corruption must win over a following partial record.
        self.check_many([(image + suffix, MAX_RECORDS, "INVALID")
                         for image in (changed_header, bad_early_record, changed_final_crc)
                         for suffix in (b"", b"\0")] +
                        [(data + b"\0", MAX_RECORDS, "TRUNCATED"),
                         (data + b"\0" * 4, MAX_RECORDS, "INVALID")])

    def test_record_count_boundary(self):
        data, expected = self.image(self.event(n) for n in range(1, MAX_RECORDS + 1))
        extra, _ = record_bytes(self.event(MAX_RECORDS + 1))
        self.check_many([(data, MAX_RECORDS, expected),
                         (data + extra, MAX_RECORDS, "INVALID"),
                         (data + b"\0", MAX_RECORDS, "INVALID")])

    @staticmethod
    def padding(wire_size):
        attributes = {}
        while wire_size:
            part = min(4107, wire_size)
            if 0 < wire_size - part < 11:
                part -= 11 - (wire_size - part)
            if part < 11:
                raise AssertionError("padding must hold a key and value prefix")
            attributes[f"k{len(attributes):02}"] = "p" * (part - 11)
            wire_size -= part
        return attributes

    def test_exact_segment_byte_boundary(self):
        header = header_bytes(self.header)
        base_size = len(record_bytes(self.event(1, attributes={}))[0])
        # Constant-width IDs and counters keep all frame sizes stable.
        full_size = base_size + 64000
        full_count = (MAX_BYTES - len(header) - base_size) // full_size
        tail_padding = MAX_BYTES - len(header) - full_count * full_size - base_size
        events = (self.event(n, attributes=self.padding(64000 if n <= full_count else tail_padding))
                  for n in range(1, full_count + 2))
        data, expected = self.image(events)
        self.assertEqual(MAX_BYTES, len(data))
        self.check_many([(data, MAX_RECORDS, expected),
                         (data[:-1], MAX_RECORDS, "TRUNCATED"),
                         (data + b"\0", MAX_RECORDS, "INVALID")])

    def test_single_segment_context_limits_remain_explicit(self):
        header = dict(self.header, segment_number=17, first_recorder_sequence=51,
                      previous_event_hash="ff" * 32)
        event = self.event(1, recorder_sequence=51, parent_event_id="outside-segment",
                           payload_hash="ab" * 32, payload_size=123)
        data, expected = self.image([event], header)
        # No prior segment, parent, payload bytes or signed anchor is supplied.
        self.check_many([(data, 1, expected)])

    def test_host_protocol_errors(self):
        self.assertEqual(0, self.run_wire(b"").returncode)
        for wire in (b"\0", b"\0" * 7, struct.pack(">II", 10001, 0),
                     struct.pack(">II", 0, MAX_BYTES + 2),
                     struct.pack(">II", 0, 2) + b"a"):
            result = self.run_wire(wire)
            self.assertEqual(2, result.returncode, result.stderr)
            self.assertEqual(b"", result.stdout)


if __name__ == "__main__":
    unittest.main()
