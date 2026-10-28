import hashlib
import json
import struct
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VECTORS = ROOT / "testdata" / "canonical-v2"

SOURCES = "AGENT RECORDER MODEL TOOL PROXY KERNEL AUDIT_READER".split()
KINDS = "RUN_STARTED RUN_COMPLETED RUN_FAILED DOCUMENT_RETRIEVED MODEL_REQUESTED MODEL_RESPONDED TOOL_REQUESTED TOOL_COMPLETED TOOL_FAILED NETWORK_REQUESTED NETWORK_COMPLETED APPROVAL_REQUESTED APPROVAL_GRANTED APPROVAL_REJECTED POLICY_ALLOWED POLICY_DENIED CAPABILITY_ALLOWED CAPABILITY_DENIED SIDE_EFFECT_PREPARED SIDE_EFFECT_COMMITTED CHECKPOINT_CREATED BUDGET_UPDATED BUDGET_EXCEEDED RUNTIME_FAILED KERNEL_EVENT_OBSERVED".split()
PHASES = "INSTANT REQUEST RESPONSE START END".split()
DECISIONS = "NONE ALLOW DENY REQUIRE_APPROVAL".split()
EFFECTS = "NONE PURE READ REVERSIBLE_WRITE IRREVERSIBLE_WRITE NONDETERMINISTIC HUMAN_APPROVAL".split()
REPLAY = "UNSPECIFIED REEXECUTE RECORDED_RESULT SIMULATE NEVER REQUIRE_APPROVAL".split()


def u16(value):
    return struct.pack(">H", value)


def u32(value):
    return struct.pack(">I", value)


def u64(value):
    return struct.pack(">Q", value)


def text(value):
    encoded = value.encode("utf-8")
    return u32(len(encoded)) + encoded


def optional(value, encode):
    return b"\x00" if value is None else b"\x01" + encode(value)


def digest(value):
    raw = bytes.fromhex(value)
    if len(raw) != 32:
        raise ValueError("digest must contain 32 bytes")
    return raw


def enum(table, name):
    return table.index(name) + 1


def canonical(logical):
    parts = [
        b"AEGIS-EVENT-V2",
        u16(logical["encoding_version"]),
        u16(logical["schema_version"]),
        text(logical["run_id"]),
        text(logical["event_id"]),
        optional(logical.get("parent_event_id"), text),
        u16(enum(SOURCES, logical["source"])),
        text(logical["source_instance_id"]),
        u64(logical["source_sequence"]),
        u64(logical["recorder_sequence"]),
        u16(enum(KINDS, logical["kind"])),
        u16(enum(PHASES, logical["phase"])),
        optional(logical.get("process_id"), u64),
        optional(logical.get("agent_id"), text),
        optional(logical.get("source_monotonic_tick"), u64),
        u64(logical["observed_at_unix_nano"] & ((1 << 64) - 1)),
        optional(logical.get("request_id"), text),
        optional(logical.get("input_hash"), digest),
        optional(logical.get("output_hash"), digest),
        optional(logical.get("payload_hash"), digest),
        u64(logical["payload_size"]),
        optional(logical.get("capability_id"), text),
        u16(enum(DECISIONS, logical["policy_decision"])),
        u16(enum(EFFECTS, logical["side_effect_class"])),
        u16(enum(REPLAY, logical["replay_behavior"])),
        optional(logical.get("idempotency_key"), text),
        digest(logical["previous_event_hash"]),
    ]
    attributes = sorted(logical["attributes"].items(), key=lambda pair: pair[0].encode("utf-8"))
    parts.append(u32(len(attributes)))
    for key, value in attributes:
        parts.extend((text(key), text(value)))
    return b"".join(parts)


class EventV2Vectors(unittest.TestCase):
    def test_permanent_vectors(self):
        paths = sorted(VECTORS.glob("*.json"))
        self.assertEqual(3, len(paths))
        for path in paths:
            with self.subTest(path=path.name):
                vector = json.loads(path.read_text(encoding="utf-8"))
                encoded = canonical(vector["event"])
                self.assertEqual(vector["canonical_hex"], encoded.hex())
                hashed = hashlib.sha256(b"AEGIS-EVENT-HASH-V2" + encoded).hexdigest()
                self.assertEqual(vector["event_hash"], hashed)


if __name__ == "__main__":
    unittest.main()
