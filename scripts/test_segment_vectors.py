"""Independent segment framing oracle; tests never rewrite permanent fixtures."""
import hashlib
import json
import struct
import unittest
from pathlib import Path

from test_event_v2_vectors import canonical


VECTORS = Path(__file__).resolve().parents[1] / "testdata" / "segment-v2"


def crc32c(data):
    # Reflected Castagnoli polynomial; no dependency on Go's table implementation.
    crc = 0xFFFFFFFF
    for byte in data:
        crc ^= byte
        for _ in range(8):
            crc = (crc >> 1) ^ (0x82F63B78 if crc & 1 else 0)
    return crc ^ 0xFFFFFFFF


def header_bytes(header):
    run_id = header["run_id"].encode("utf-8")
    prefix = b"AEGIS-SEGMENT-V2" + struct.pack(">HI", 2, len(run_id)) + run_id
    prefix += struct.pack(">IQ", header["segment_number"], header["first_recorder_sequence"])
    prefix += bytes.fromhex(header["previous_event_hash"])
    prefix += struct.pack(">q", header["created_at_unix_nano"])
    return prefix + struct.pack(">I", crc32c(prefix))


def record_bytes(logical):
    encoded = canonical(logical)
    hashed = hashlib.sha256(b"AEGIS-EVENT-HASH-V2" + encoded).digest()
    prefix = struct.pack(">I", len(encoded) + len(hashed)) + encoded + hashed
    return prefix + struct.pack(">I", crc32c(prefix)), hashed.hex()


class SegmentV2Vectors(unittest.TestCase):
    def test_castagnoli_known_answer(self):
        self.assertEqual(0, crc32c(b""))
        self.assertEqual(0xE3069283, crc32c(b"123456789"))

    def test_permanent_vectors(self):
        paths = sorted(VECTORS.glob("*.json"))
        self.assertEqual(3, len(paths))
        for path in paths:
            with self.subTest(path=path.name):
                fixture = json.loads(path.read_text(encoding="utf-8"))
                for segment in fixture["segments"]:
                    encoded = header_bytes(segment["header"])
                    self.assertEqual(segment["header_hex"], encoded.hex())
                    for record in segment["records"]:
                        self.assertEqual(record["offset"], len(encoded))
                        framed, hashed = record_bytes(record["event"])
                        self.assertEqual(record["event_hash"], hashed)
                        self.assertEqual(record["length"], len(framed))
                        encoded += framed
                    self.assertEqual(segment["segment_hex"], encoded.hex())


if __name__ == "__main__":
    unittest.main()
