"""Host validation of the independent freestanding C oracle, not target acceptance."""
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

from test_event_v2_vectors import canonical, SOURCES, KINDS, PHASES, DECISIONS, EFFECTS, REPLAY


ROOT = Path(__file__).resolve().parents[1]
DOMAIN = b"AEGIS-EVENT-HASH-V2"
MAXIMUM = 128 * 1024


def fields(data):
    """Locate fields for deliberate wire corruption; never produce expected bytes."""
    offset = 0
    result = {}

    def fixed(name, size):
        nonlocal offset
        result[name] = (offset, size)
        offset += size

    def text(name):
        length = struct.unpack_from(">I", data, offset)[0]
        fixed(name, 4 + length)

    def optional(name, size=None):
        yes = data[offset]
        fixed(name + ".presence", 1)
        if yes:
            text(name) if size is None else fixed(name, size)

    fixed("domain", 14)
    fixed("encoding_version", 2)
    fixed("schema_version", 2)
    text("run_id")
    text("event_id")
    optional("parent_event_id")
    fixed("source", 2)
    text("source_instance_id")
    fixed("source_sequence", 8)
    fixed("recorder_sequence", 8)
    fixed("kind", 2)
    fixed("phase", 2)
    optional("process_id", 8)
    optional("agent_id")
    optional("source_monotonic_tick", 8)
    fixed("observed_at_unix_nano", 8)
    optional("request_id")
    for name in ("input_hash", "output_hash", "payload_hash"):
        optional(name, 32)
    fixed("payload_size", 8)
    optional("capability_id")
    for name in ("policy_decision", "side_effect_class", "replay_behavior"):
        fixed(name, 2)
    optional("idempotency_key")
    fixed("previous_event_hash", 32)
    fixed("attributes_count", 4)
    return result


class EventV2C(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temp = tempfile.TemporaryDirectory(prefix="aegis-c-event-")
        cls.addClassCleanup(cls.temp.cleanup)
        cls.binary = Path(cls.temp.name) / "event-v2"
        command = shlex.split(os.environ.get("CC", "cc"))
        command += ["-std=c11", "-Wall", "-Wextra", "-Werror", "-pedantic", "-O2"]
        command += shlex.split(os.environ.get("AEGIS_C_TEST_FLAGS", ""))
        command += [str(ROOT / "scripts/c/event_v2.c"),
                    str(ROOT / "scripts/c/event_v2_host.c"), "-o", str(cls.binary)]
        subprocess.run(command, check=True, capture_output=True, timeout=30)
        cls.vectors = [json.loads(p.read_bytes()) for p in
                       sorted((ROOT / "testdata/canonical-v2").glob("*.json"))]
        cls.minimal = cls.vectors[0]["event"]

    def run_wire(self, wire):
        return subprocess.run([str(self.binary)], input=wire, capture_output=True,
                              timeout=20, check=False)

    def check_many(self, cases):
        wire = b"".join(struct.pack(">I", len(data)) + data for data, _ in cases)
        result = self.run_wire(wire)
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual([expected for _, expected in cases],
                         result.stdout.decode("ascii").splitlines())

    def check_logical(self, logical, valid):
        data = canonical(logical)
        expected = hashlib.sha256(DOMAIN + data).hexdigest() if valid else "INVALID"
        self.check_many([(data, expected)])

    def test_permanent_event_and_segment_record_bytes(self):
        self.assertEqual(3, len(self.vectors))
        cases = [(bytes.fromhex(v["canonical_hex"]), v["event_hash"])
                 for v in self.vectors]
        paths = sorted((ROOT / "testdata/segment-v2").glob("*.json"))
        self.assertEqual(3, len(paths))
        for path in paths:
            for segment in json.loads(path.read_bytes())["segments"]:
                image = bytes.fromhex(segment["segment_hex"])
                for record in segment["records"]:
                    start = record["offset"] + 4
                    end = record["offset"] + record["length"] - 36
                    cases.append((image[start:end], record["event_hash"]))
        self.check_many(cases)

    def test_every_truncation_and_trailing_bytes(self):
        cases = []
        for v in self.vectors:
            data = bytes.fromhex(v["canonical_hex"])
            cases += [(data[:n], "INVALID") for n in range(len(data))]
            cases += [(data + suffix, "INVALID") for suffix in (b"\0", data)]
        self.check_many(cases)

    def test_wire_versions_enums_presence_and_lengths(self):
        cases = []
        for v in self.vectors:
            data = bytes.fromhex(v["canonical_hex"])
            for name, (offset, size) in fields(data).items():
                replacements = []
                if name.endswith(".presence"):
                    replacements = [b"\x02", b"\xff"]
                elif name in ("encoding_version", "schema_version"):
                    replacements = [b"\0\0", b"\0\x01", b"\xff\xff"]
                elif name in ("source", "kind", "phase", "policy_decision",
                              "side_effect_class", "replay_behavior"):
                    replacements = [b"\0\0", b"\xff\xff"]
                elif name in ("source_sequence", "recorder_sequence", "process_id"):
                    replacements = [b"\0" * 8]
                elif name == "domain":
                    replacements = [b"X" * size]
                elif name == "attributes_count":
                    replacements = [struct.pack(">I", 33), b"\xff" * 4]
                elif name in ("run_id", "event_id", "source_instance_id", "agent_id",
                              "parent_event_id", "request_id", "capability_id", "idempotency_key"):
                    replacements = [b"\xff" * 4 + data[offset+4:offset+size]]
                for replacement in replacements:
                    cases.append((data[:offset] + replacement + data[offset+size:], "INVALID"))
        self.check_many(cases)

    def test_ids_optional_text_and_payload_limits(self):
        cases = []
        for field in ("run_id", "event_id", "parent_event_id"):
            for value in ("", "a" * 129, "-bad", "a.b", "é", "a\0", "A", "a" * 128):
                e = copy.deepcopy(self.minimal)
                e[field] = value
                data = canonical(e)
                valid = value in ("A", "a" * 128)
                cases.append((data, hashlib.sha256(DOMAIN + data).hexdigest() if valid else "INVALID"))
        for field in ("source_instance_id", "agent_id", "request_id", "capability_id", "idempotency_key"):
            for length in (0, 1, 256, 257):
                e = copy.deepcopy(self.minimal)
                e[field] = "x" * length
                data = canonical(e)
                expected = hashlib.sha256(DOMAIN + data).hexdigest() if 1 <= length <= 256 else "INVALID"
                cases.append((data, expected))
        e = copy.deepcopy(self.minimal)
        e["parent_event_id"] = e["event_id"]
        cases.append((canonical(e), "INVALID"))
        for present in (False, True):
            for length in (0, 1, 1048576, 1048577):
                e = copy.deepcopy(self.minimal)
                e["payload_size"] = length
                if present:
                    e["payload_hash"] = "00" * 32
                data = canonical(e)
                valid = length <= 1048576 and (present or length == 0)
                cases.append((data, hashlib.sha256(DOMAIN + data).hexdigest() if valid else "INVALID"))
        self.check_many(cases)

    def test_all_assigned_enums(self):
        cases = []
        for field, values in (("source", SOURCES), ("kind", KINDS), ("phase", PHASES),
                              ("policy_decision", DECISIONS), ("side_effect_class", EFFECTS),
                              ("replay_behavior", REPLAY)):
            for value in values:
                e = copy.deepcopy(self.minimal)
                e[field] = value
                data = canonical(e)
                cases.append((data, hashlib.sha256(DOMAIN + data).hexdigest()))
        self.check_many(cases)

    def test_utf8_scalar_validation(self):
        good = [b"\0", b"\x7f", "é".encode(), "世界".encode(), "🙂".encode(),
                b"\xed\x9f\xbf", b"\xee\x80\x80", b"\xf4\x8f\xbf\xbf"]
        bad = [b"\x80", b"\xc0\x80", b"\xc1\xbf", b"\xc2", b"\xe0\x80\x80",
               b"\xed\xa0\x80", b"\xed\xbf\xbf", b"\xf0\x80\x80\x80",
               b"\xf4\x90\x80\x80", b"\xf5\x80\x80\x80", b"\xe2A\x80",
               b"\xf0\x9f\x99", b"\xff"]
        cases = []
        for raw in good + bad:
            e = copy.deepcopy(self.minimal)
            e["source_instance_id"] = "x" * len(raw)
            data = canonical(e)
            offset, size = fields(data)["source_instance_id"]
            data = data[:offset+4] + raw + data[offset+size:]
            expected = hashlib.sha256(DOMAIN + data).hexdigest() if raw in good else "INVALID"
            cases.append((data, expected))
        self.check_many(cases)

    def test_attributes_bounds_and_byte_order(self):
        for attrs, valid in [({"": ""}, False), ({"x" * 65: ""}, False),
                             ({"x": "v" * 4097}, False),
                             ({str(i): "" for i in range(32)}, True),
                             ({str(i): "" for i in range(33)}, False),
                             ({"a": "", "a\0": "\0", "é": "🙂"}, True)]:
            e = copy.deepcopy(self.minimal)
            e["attributes"] = attrs
            self.check_logical(e, valid)
        # Exactly the aggregate byte budget, then one over, keeping each value legal.
        for delta in (0, 1):
            e = copy.deepcopy(self.minimal)
            e["attributes"] = {f"{i:02d}": "v" * (4094 + (delta if i == 0 else 0))
                               for i in range(16)}
            self.check_logical(e, delta == 0)
        e = copy.deepcopy(self.minimal)
        e["attributes"] = {"a": "", "b": ""}
        data = canonical(e)
        offset, _ = fields(data)["attributes_count"]
        start = offset + 4
        pair_length = 9
        self.check_many([(data[:start] + data[start+pair_length:] + data[start:start+pair_length], "INVALID"),
                         (data[:start+pair_length] + data[start:start+pair_length], "INVALID")])

    def test_hash_padding_and_integer_boundaries(self):
        cases = []
        for length in list(range(192)) + [4095, 4096]:
            e = copy.deepcopy(self.minimal)
            e["attributes"] = {"padding": "p" * length}
            e["source_monotonic_tick"] = 0
            e["process_id"] = (1 << 64) - 1
            e["observed_at_unix_nano"] = -1
            data = canonical(e)
            cases.append((data, hashlib.sha256(DOMAIN + data).hexdigest()))
        self.check_many(cases)

    def test_batch_framing_and_oversize(self):
        self.check_many([(b"x" * MAXIMUM, "INVALID"), (b"x" * (MAXIMUM + 1), "INVALID")])
        self.assertEqual(0, self.run_wire(b"").returncode)
        for wire in (b"\0", b"\0\0\0", struct.pack(">I", 3) + b"ab",
                     struct.pack(">I", MAXIMUM + 2), b"\xff" * 4):
            with self.subTest(wire=wire[:4]):
                result = self.run_wire(wire)
                self.assertEqual(2, result.returncode, result.stderr)
                self.assertEqual(b"", result.stdout)


if __name__ == "__main__":
    unittest.main()
