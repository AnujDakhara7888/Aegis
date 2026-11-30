"""Independent host C complete-run checks; no SBUnix target acceptance."""
import copy
import itertools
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
ZERO = "00" * 32


class RunVerifyC(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temp = tempfile.TemporaryDirectory(prefix="aegis-c-run-")
        cls.addClassCleanup(cls.temp.cleanup)
        cls.binary = Path(cls.temp.name) / "run-verify"
        command = shlex.split(os.environ.get("CC", "cc"))
        command += ["-std=c11", "-Wall", "-Wextra", "-Werror", "-pedantic", "-O2"]
        command += shlex.split(os.environ.get("AEGIS_C_TEST_FLAGS", ""))
        command += [str(ROOT / "scripts/c" / name) for name in
                    ("event_v2.c", "segment_v2.c", "run_verify_host.c")]
        subprocess.run(command + ["-o", str(cls.binary)], check=True,
                       capture_output=True, timeout=30)
        cls.fixtures = [json.loads(p.read_bytes()) for p in
                        sorted((ROOT / "testdata/segment-v2").glob("*.json"))]
        if len(cls.fixtures) != 3:
            raise AssertionError("three permanent fixtures required")
        cls.linked_fixture = next(f for f in cls.fixtures if len(f["segments"]) > 1)
        cls.header = cls.linked_fixture["segments"][0]["header"]
        cls.base = cls.linked_fixture["segments"][0]["records"][0]["event"]

    def run_wire(self, wire):
        return subprocess.run([str(self.binary)], input=wire, capture_output=True,
                              check=False, timeout=30)

    def check_many(self, cases):
        wire = bytearray()
        for run, images, capacity, _ in cases:
            run = run.encode("utf-8")
            wire += struct.pack(">III", capacity, len(run), len(images)) + run
            for image in images:
                wire += struct.pack(">I", len(image)) + image
        result = self.run_wire(wire)
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual([expected for _, _, _, expected in cases],
                         result.stdout.decode("ascii").splitlines())

    def event(self, n, **changes):
        value = copy.deepcopy(self.base)
        value.update(event_id=f"e{n:05}", recorder_sequence=n, source_sequence=n)
        value.pop("parent_event_id", None)
        value.update(changes)
        return value

    def images(self, groups):
        images, headers, parts = [], [], []
        previous, count = ZERO, 0
        for number, events in enumerate(groups, 1):
            header = dict(self.header, segment_number=number,
                          first_recorder_sequence=count + 1, previous_event_hash=previous)
            records = []
            for event in events:
                event = dict(event, previous_event_hash=previous)
                record, previous = record_bytes(event)
                records.append(record)
                count += 1
            images.append(header_bytes(header) + b"".join(records))
            headers.append(header)
            parts.append(b"".join(records))
        return images, f"OK {count} {previous}", headers, parts

    def test_permanent_runs_and_standalone_refusal(self):
        cases = []
        for fixture in self.fixtures:
            segments = fixture["segments"]
            images = [bytes.fromhex(s["segment_hex"]) for s in segments]
            records = [r for s in segments for r in s["records"]]
            terminal = records[-1]["event_hash"] if records else ZERO
            expected = (f"OK {len(records)} {terminal}" if fixture["scope"] == "run"
                        else "INVALID")
            cases.append(("run-1", images, 10000, expected))
        self.check_many(cases)

    def test_every_fixture_cut_and_nonterminal_truncation(self):
        segments = self.linked_fixture["segments"]
        images = [bytes.fromhex(s["segment_hex"]) for s in segments]
        cases = []
        count, terminal = 0, ZERO
        for index, segment in enumerate(segments):
            boundaries = {len(bytes.fromhex(segment["header_hex"])):
                          f"OK {count} {terminal}"}
            for record in segment["records"]:
                count += 1
                terminal = record["event_hash"]
                boundaries[record["offset"] + record["length"]] = f"OK {count} {terminal}"
            for cut in range(len(images[index]) + 1):
                prefix = images[:index] + [images[index][:cut]]
                cases.append(("run-1", prefix, 100, boundaries.get(cut, "TRUNCATED")))
                if index + 1 < len(images) and cut < len(images[index]):
                    cases.append(("run-1", prefix + images[index + 1:], 100, "INVALID"))
        self.check_many(cases)

    def test_all_partitions_preserve_cross_segment_parents_and_sources(self):
        events = [self.event(1), self.event(2, source="TOOL", source_sequence=1),
                  self.event(3, parent_event_id="e00001", source_sequence=2),
                  self.event(4, parent_event_id="e00002", source="TOOL", source_sequence=2)]
        cases = []
        for cuts in itertools.product((False, True), repeat=3):
            groups = [[events[0]]]
            for split, event in zip(cuts, events[1:]):
                if split:
                    groups.append([])
                groups[-1].append(event)
            for final_empty in (False, True):
                images, expected, _, _ = self.images(groups + ([[]] if final_empty else []))
                cases.append(("run-1", images, 4, expected))
        self.check_many(cases)

    def test_rehashed_global_history_failures_precede_partial_tails(self):
        cases = []
        for events in (
            [self.event(1, parent_event_id="missing")],
            [self.event(1, parent_event_id="e00002"), self.event(2)],
            [self.event(1), self.event(2, parent_event_id="missing")],
            [self.event(1), self.event(2, event_id="e00001")],
            [self.event(1, source_sequence=2)],
            [self.event(1), self.event(2, source_sequence=1)],
            [self.event(1), self.event(2, source_sequence=3)],
            [self.event(1), self.event(2, source="TOOL", source_sequence=2)],
            [self.event(1), self.event(2, source_instance_id="new")],
            [self.event(1), self.event(3)],
            [self.event(1), self.event(2, run_id="other")],
        ):
            images, _, _, _ = self.images([[e] for e in events])
            for suffix in (b"", b"\0"):
                cases.append(("run-1", images[:-1] + [images[-1] + suffix], 100, "INVALID"))
        self.check_many(cases)

    def test_header_binding_empty_and_boundary_failures(self):
        images, _, headers, parts = self.images([[self.event(1)], [self.event(2)]])
        cases = []
        for i in (0, 1):
            for changes in (dict(run_id="other"), dict(segment_number=17),
                            dict(first_recorder_sequence=7), dict(previous_event_hash="ff" * 32)):
                broken = images.copy()
                broken[i] = header_bytes(dict(headers[i], **changes)) + parts[i]
                for suffix in (b"", b"\0"):
                    cases.append(("run-1", broken[:-1] + [broken[-1] + suffix], 100, "INVALID"))
        empty, empty_ok, _, _ = self.images([[]])
        cases += [("run-1", empty, 0, empty_ok), ("run-1", [], 0, "INVALID"),
                  ("run-1", images[::-1], 100, "INVALID"),
                  ("other", images, 100, "INVALID")]
        for groups in ([[], [self.event(1)]], [[self.event(1)], [], []]):
            bad, _, _, _ = self.images(groups)
            cases.append(("run-1", bad, 100, "INVALID"))
        for run in ("", "-bad", "bad/x", "é", "x" * 129):
            cases.append((run, empty, 0, "INVALID"))
        self.check_many(cases)

    def test_capacity_reuse_and_exact_source_identity(self):
        events = [self.event(1, source_instance_id="x\0a"),
                  self.event(2, source_instance_id="x\0b", source_sequence=1),
                  self.event(3, source_instance_id="x\0a", source_sequence=2),
                  self.event(4, source_instance_id="é" * 128, source_sequence=1),
                  self.event(5, source_instance_id="é" * 128, source_sequence=2)]
        images, expected, _, _ = self.images([[e] for e in events])
        empty, empty_ok, _, _ = self.images([[]])
        self.check_many([("run-1", images, n, "INVALID") for n in range(5)] +
                        [("run-1", images, 5, expected), ("run-1", empty, 0, empty_ok),
                         ("run-1", images, 100, expected), ("run-1", images, 1, "INVALID")])

    def test_relinked_bad_predecessor_and_corrupt_frame(self):
        images, _, headers, parts = self.images([[self.event(1)], [self.event(2)]])
        record, _ = record_bytes(dict(self.event(2), previous_event_hash="ff" * 32))
        bad_crc = parts[1][:-1] + bytes([parts[1][-1] ^ 1])
        cases = []
        for part in (record, bad_crc):
            for suffix in (b"", b"\0"):
                cases.append(("run-1", [images[0], header_bytes(headers[1]) + part + suffix],
                              10, "INVALID"))
        self.check_many(cases)

    def test_segment_limits_and_global_scratch(self):
        events = [self.event(n) for n in range(1, 10002)]
        images, expected, headers, parts = self.images([events[:10000], events[10000:]])
        oversized, _, _, _ = self.images([events])
        self.check_many([("run-1", images, 10001, expected),
                         ("run-1", images, 10000, "INVALID"),
                         ("run-1", oversized, 10001, "INVALID"),
                         ("run-1", [header_bytes(headers[0]) + parts[0] + b"\0"], 10001, "INVALID"),
                         ("run-1", [b"\0" * (16 * 1024 * 1024 + 1)], 0, "INVALID")])

    def test_exact_byte_limit_and_linked_continuation(self):
        # Reuse only the generated padding helper, not another checker/oracle.
        import test_segment_verify_c
        padding = test_segment_verify_c.SegmentVerifyC.padding
        limit = 16 * 1024 * 1024
        base_size = len(record_bytes(self.event(1, attributes={}))[0])
        full_size = base_size + 64000
        full_count = (limit - len(header_bytes(self.header)) - base_size) // full_size
        tail_padding = limit - len(header_bytes(self.header)) - full_count * full_size - base_size
        events = [self.event(n, attributes=padding(64000 if n <= full_count else tail_padding))
                  for n in range(1, full_count + 2)]
        images, expected, _, _ = self.images([events, [self.event(full_count + 2)]])
        self.assertEqual(limit, len(images[0]))
        prefix, prefix_ok, _, _ = self.images([events])
        self.check_many([("run-1", images, 1000, expected),
                         ("run-1", prefix, 1000, prefix_ok),
                         ("run-1", [prefix[0][:-1]], 1000, "TRUNCATED"),
                         ("run-1", [prefix[0] + b"\0"], 1000, "INVALID"),
                         ("run-1", [images[0][:-1], images[1]], 1000, "INVALID")])

    def test_open_run_limits_blobs_and_deleted_suffix(self):
        images, expected, _, _ = self.images([
            [self.event(1, payload_hash="ab" * 32, payload_size=123)], [self.event(2)]])
        prefix, prefix_ok, _, _ = self.images([
            [self.event(1, payload_hash="ab" * 32, payload_size=123)]])
        # No blob bytes or external terminal anchor supplied: these still pass.
        self.check_many([("run-1", images, 2, expected), ("run-1", prefix, 1, prefix_ok)])

    def test_host_protocol_errors(self):
        self.assertEqual(0, self.run_wire(b"").returncode)
        for wire in (b"\0", b"\0" * 11, struct.pack(">III", 20001, 0, 0),
                     struct.pack(">III", 0, 130, 0), struct.pack(">III", 0, 0, 9),
                     struct.pack(">III", 0, 1, 0), struct.pack(">III", 0, 0, 1),
                     struct.pack(">IIII", 0, 0, 1, 16 * 1024 * 1024 + 2),
                     struct.pack(">IIII", 0, 0, 1, 1)):
            result = self.run_wire(wire)
            self.assertEqual(2, result.returncode, result.stderr)
            self.assertEqual(b"", result.stdout)


if __name__ == "__main__":
    unittest.main()
