"""Independent C retained-tail checks; inspection never authorizes repair."""
import itertools
import struct
import subprocess
import unittest

import test_run_verify_c as run_checks
from test_segment_vectors import header_bytes, record_bytes


class TailInspectC(unittest.TestCase):
    # Share only test input construction/compiler plumbing, not expected results
    # or another checker's implementation. No inherited test cases are collected.
    event = run_checks.RunVerifyC.event
    images = run_checks.RunVerifyC.images
    check_many = run_checks.RunVerifyC.check_many

    @classmethod
    def setUpClass(cls):
        run_checks.RunVerifyC.setUpClass.__func__(cls)

    def run_wire(self, wire):
        return subprocess.run([str(self.binary), "--inspect-tail"], input=wire,
                              capture_output=True, check=False, timeout=30)

    @staticmethod
    def report(expected, retained, incomplete=0):
        return f"{expected} {retained} {incomplete}"

    def test_permanent_runs_every_cut_pinned_retained_boundaries(self):
        cases = []
        for fixture in self.fixtures:
            images = [bytes.fromhex(s["segment_hex"]) for s in fixture["segments"]]
            if fixture["scope"] != "run":
                cases.append(("run-1", images, 100, "INVALID"))
                continue
            count, terminal = 0, run_checks.ZERO
            for index, segment in enumerate(fixture["segments"]):
                header_size = len(bytes.fromhex(segment["header_hex"]))
                boundaries = [(header_size, count, terminal)]
                for record in segment["records"]:
                    count += 1
                    terminal = record["event_hash"]
                    boundaries.append((record["offset"] + record["length"], count, terminal))
                for cut in range(len(images[index]) + 1):
                    if cut < header_size:
                        expected, capacity = "TRUNCATED", 100
                    else:
                        boundary, capacity, hashed = max(b for b in boundaries if b[0] <= cut)
                        expected = self.report(f"OK {capacity} {hashed}", boundary, cut - boundary)
                    cases.append(("run-1", images[:index] + [images[index][:cut]],
                                  capacity, expected))
        self.check_many(cases)

    def test_nonterminal_cuts_and_partial_headers_return_no_report(self):
        images = [bytes.fromhex(s["segment_hex"]) for s in self.linked_fixture["segments"]]
        self.check_many([("run-1", [images[0][:cut], images[1]], 100, "INVALID")
                         for cut in range(len(images[0]))])

    def test_all_partitions_complete_and_partial_final_record(self):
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
            images, expected, _, _ = self.images(groups)
            record, _ = record_bytes(self.event(5, source_sequence=3,
                                               previous_event_hash=expected.split()[2]))
            for cut in (0, 1, 3, 4, len(record) - 1):
                cases.append(("run-1", images[:-1] + [images[-1] + record[:cut]], 4,
                              self.report(expected, len(images[-1]), cut)))
            empty, empty_ok, _, _ = self.images(groups + [[]])
            cases.append(("run-1", empty, 4, self.report(empty_ok, len(empty[-1]))))
        self.check_many(cases)

    def test_retained_global_corruption_cannot_hide_behind_fragment(self):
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
            for groups in ([events], [[e] for e in events]):
                images, _, _, _ = self.images(groups)
                for suffix in (b"", b"\0", struct.pack(">I", 2000)):
                    cases.append(("run-1", images[:-1] + [images[-1] + suffix],
                                  len(events), "INVALID"))
        self.check_many(cases)

    def test_complete_corruption_and_invalid_lengths_fail_closed(self):
        images, _, _, _ = self.images([[self.event(1)], [self.event(2)]])
        cases = []
        for length in (0, 31, 128 * 1024 + 33, 0xffffffff):
            cases.append(("run-1", images[:-1] + [images[-1] + struct.pack(">I", length)],
                          2, "INVALID"))
        broken = images[-1][:-1] + bytes([images[-1][-1] ^ 1])
        for suffix in (b"", b"\0"):
            cases.append(("run-1", [images[0], broken + suffix], 100, "INVALID"))
        # An incomplete next record has no authoritative parent/run/source fields.
        wrong, _ = record_bytes(self.event(3, run_id="other", parent_event_id="missing"))
        valid, expected, _, _ = self.images([[self.event(1)], [self.event(2)]])
        cases.append(("run-1", valid[:-1] + [valid[-1] + wrong[:-1]], 2,
                      self.report(expected, len(valid[-1]), len(wrong) - 1)))
        cases.append(("run-1", valid[:-1] + [valid[-1] + wrong], 3, "INVALID"))
        self.check_many(cases)

    def test_header_binding_empty_segments_and_no_images(self):
        images, _, headers, parts = self.images([[self.event(1)], [self.event(2)]])
        cases = [("run-1", [], 0, "INVALID"), ("other", images, 100, "INVALID"),
                 ("run-1", images[::-1], 100, "INVALID")]
        for index in (0, 1):
            for changes in (dict(run_id="other"), dict(segment_number=7),
                            dict(first_recorder_sequence=9), dict(previous_event_hash="ff" * 32)):
                broken = images.copy()
                broken[index] = header_bytes(dict(headers[index], **changes)) + parts[index]
                cases.append(("run-1", broken[:-1] + [broken[-1] + b"\0"], 100, "INVALID"))
        for groups in ([[], [self.event(1)]], [[self.event(1)], [], []]):
            bad, _, _, _ = self.images(groups)
            cases.append(("run-1", bad, 100, "INVALID"))
        empty, expected, _, _ = self.images([[]])
        cases += [("run-1", empty, 0, self.report(expected, len(empty[0]))),
                  ("run-1", [empty[0] + b"\0"], 0, self.report(expected, len(empty[0]), 1))]
        for run in ("", "-bad", "bad/x", "é", "x" * 129):
            cases.append((run, empty, 0, "INVALID"))
        self.check_many(cases)

    def test_capacity_counts_retained_records_and_state_is_reusable(self):
        events = [self.event(1, source_instance_id="x\0a"),
                  self.event(2, source_instance_id="x\0b", source_sequence=1),
                  self.event(3, source_instance_id="x\0a", source_sequence=2),
                  self.event(4, source_instance_id="é" * 128, source_sequence=1)]
        images, expected, _, _ = self.images([[e] for e in events])
        fragment = struct.pack(">I", 2000)
        partial = images[:-1] + [images[-1] + fragment]
        cases = [("run-1", partial, n, "INVALID") for n in range(4)]
        cases += [("run-1", partial, 4, self.report(expected, len(images[-1]), 4)),
                  ("run-1", images, 4, self.report(expected, len(images[-1]))),
                  ("run-1", partial, 3, "INVALID"),
                  ("run-1", partial, 100, self.report(expected, len(images[-1]), 4))]
        self.check_many(cases)

    def test_record_limit_and_global_scratch_across_segments(self):
        events = [self.event(n) for n in range(1, 10002)]
        images, expected, _, _ = self.images([events[:10000], events[10000:]])
        prefix, prefix_ok, _, _ = self.images([events[:9999]])
        oversized, _, _, _ = self.images([events])
        self.check_many([
            ("run-1", images, 10001, self.report(expected, len(images[-1]))),
            ("run-1", images[:-1] + [images[-1] + b"\0"], 10001,
             self.report(expected, len(images[-1]), 1)),
            ("run-1", [images[0] + b"\0"], 10000, "INVALID"),
            ("run-1", images, 10000, "INVALID"),
            ("run-1", oversized, 10001, "INVALID"),
            ("run-1", [prefix[0] + b"\0"], 9999, self.report(prefix_ok, len(prefix[0]), 1)),
            ("run-1", [b"\0" * (16 * 1024 * 1024 + 1)], 0, "INVALID")])

    def test_exact_byte_limit_complete_and_incomplete_last_crc(self):
        import test_segment_verify_c
        padding = test_segment_verify_c.SegmentVerifyC.padding
        limit = 16 * 1024 * 1024
        base_size = len(record_bytes(self.event(1, attributes={}))[0])
        full_size = base_size + 64000
        full_count = (limit - len(header_bytes(self.header)) - base_size) // full_size
        tail_padding = limit - len(header_bytes(self.header)) - full_count * full_size - base_size
        events = [self.event(n, attributes=padding(64000 if n <= full_count else tail_padding))
                  for n in range(1, full_count + 2)]
        images, expected, _, parts = self.images([events, [self.event(full_count + 2)]])
        self.assertEqual(limit, len(images[0]))
        last_record_size = len(record_bytes(events[-1])[0])
        retained = limit - last_record_size
        # Frozen framing locations are covered above; generated exact-limit data
        # use the independently constructed previous record's hash as the anchor.
        previous = parts[0][-last_record_size - 36:-last_record_size - 4].hex()
        prefix_ok = f"OK {full_count} {previous}"
        self.check_many([
            ("run-1", images, 1000, self.report(expected, len(images[-1]))),
            ("run-1", [images[0][:-1]], 1000, self.report(prefix_ok, retained,
                                                       last_record_size - 1)),
            ("run-1", [images[0] + b"\0"], 1000, "INVALID"),
            ("run-1", [images[0][:-1], images[1]], 1000, "INVALID")])

    def test_inspection_does_not_check_blobs_or_authenticate_deleted_suffix(self):
        events = [self.event(1, payload_hash="ab" * 32, payload_size=123), self.event(2)]
        images, expected, _, _ = self.images([[e] for e in events])
        prefix, prefix_ok, _, _ = self.images([[events[0]]])
        self.check_many([("run-1", images, 2, self.report(expected, len(images[-1]))),
                         ("run-1", prefix, 1, self.report(prefix_ok, len(prefix[0]))),
                         ("run-1", [images[0] + record_bytes(events[1])[0][:7]], 1,
                          self.report(prefix_ok, len(images[0]), 7))])

    def test_host_protocol_errors(self):
        run_checks.RunVerifyC.test_host_protocol_errors(self)
        for arguments in (["--unknown"], ["--inspect-tail", "extra"]):
            result = subprocess.run([str(self.binary), *arguments], capture_output=True,
                                    timeout=30, check=False)
            self.assertEqual(2, result.returncode)
            self.assertEqual(b"", result.stdout)


if __name__ == "__main__":
    unittest.main()
