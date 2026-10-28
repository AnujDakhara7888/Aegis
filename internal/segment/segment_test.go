package segment

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"testing"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/eventv2"
)

func pointer[T any](value T) *T { return &value }

func logical(id string, sequence uint64, previous event.Digest) eventv2.Event {
	return eventv2.Event{
		EncodingVersion:   2,
		SchemaVersion:     2,
		RunID:             "run-1",
		EventID:           id,
		Source:            event.SourceRecorder,
		SourceInstanceID:  "recorder-1",
		SourceSequence:    sequence,
		RecorderSequence:  sequence,
		Kind:              event.KindRunStarted,
		Phase:             event.PhaseInstant,
		PolicyDecision:    event.PolicyDecisionNone,
		SideEffectClass:   event.SideEffectClassNone,
		ReplayBehavior:    event.ReplayBehaviorUnspecified,
		PreviousEventHash: previous,
		Attributes:        map[string]string{},
	}
}

func buildSegment(t *testing.T) ([]byte, []eventv2.Event) {
	t.Helper()
	header, err := EncodeHeader(Header{RunID: "run-1", SegmentNumber: 1, FirstRecorderSequence: 1, CreatedAtUnixNano: -1})
	if err != nil {
		t.Fatal(err)
	}
	first := logical("event-1", 1, event.Digest{})
	firstHash, _ := eventv2.Hash(first)
	second := logical("event-2", 2, firstHash)
	result := append([]byte(nil), header...)
	for _, value := range []eventv2.Event{first, second} {
		record, err := EncodeRecord(value)
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, record...)
	}
	return result, []eventv2.Event{first, second}
}

func TestHeaderRoundTripAndValidation(t *testing.T) {
	want := Header{RunID: "run-1", SegmentNumber: 7, FirstRecorderSequence: 99, PreviousEventHash: event.Digest{1}, CreatedAtUnixNano: -2}
	encoded, err := EncodeHeader(want)
	if err != nil {
		t.Fatal(err)
	}
	got, consumed, err := DecodeHeader(encoded)
	if err != nil || got != want || consumed != len(encoded) {
		t.Fatalf("header round trip failed: %+v, %d, %v", got, consumed, err)
	}
	for _, invalid := range []Header{
		{},
		{RunID: "../run", SegmentNumber: 1, FirstRecorderSequence: 1},
		{RunID: "run-1", FirstRecorderSequence: 1},
		{RunID: "run-1", SegmentNumber: 1},
	} {
		if _, err := EncodeHeader(invalid); err == nil {
			t.Fatal("accepted invalid header")
		}
	}
}

func TestRecordAndSegmentVerification(t *testing.T) {
	data, logicalEvents := buildSegment(t)
	header, records, err := Verify(data)
	if err != nil || header.RunID != "run-1" || len(records) != 2 {
		t.Fatalf("segment verification failed: %+v, %+v, %v", header, records, err)
	}
	for index, record := range records {
		if record.Event.EventID != logicalEvents[index].EventID || record.Offset <= 0 || record.Length <= 0 {
			t.Fatal("record metadata is incorrect")
		}
	}
}

func TestTruncatedAndCorruptDataAreDistinct(t *testing.T) {
	data, _ := buildSegment(t)
	if _, _, err := Verify(data[:10]); !errors.Is(err, ErrTruncated) {
		t.Fatalf("short header was not truncated: %v", err)
	}
	if _, _, err := Verify(data[:len(data)-1]); !errors.Is(err, ErrTruncated) {
		t.Fatalf("short final record was not truncated: %v", err)
	}

	headerCorrupt := append([]byte(nil), data...)
	headerCorrupt[len(Magic)+2+4] ^= 1
	if _, _, err := Verify(headerCorrupt); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("header corruption was not detected: %v", err)
	}

	_, headerLength, err := DecodeHeader(data)
	if err != nil {
		t.Fatal(err)
	}
	recordCorrupt := append([]byte(nil), data...)
	recordCorrupt[headerLength+5] ^= 1
	if _, _, err := Verify(recordCorrupt); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("record corruption was not detected: %v", err)
	}

	oversized := append([]byte(nil), data[:headerLength]...)
	oversized = binary.BigEndian.AppendUint32(oversized, MaxRecordBody+1)
	if _, _, err := Verify(oversized); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("oversized body was not rejected: %v", err)
	}
}

func TestSegmentRejectsWrongRunSequenceAndPredecessor(t *testing.T) {
	tests := []struct {
		name   string
		change func(*eventv2.Event)
	}{
		{"run", func(e *eventv2.Event) { e.RunID = "run-2" }},
		{"sequence", func(e *eventv2.Event) { e.RecorderSequence = 2 }},
		{"predecessor", func(e *eventv2.Event) { e.PreviousEventHash = event.Digest{9} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			header, err := EncodeHeader(Header{RunID: "run-1", SegmentNumber: 1, FirstRecorderSequence: 1})
			if err != nil {
				t.Fatal(err)
			}
			candidate := logical("event-1", 1, event.Digest{})
			test.change(&candidate)
			record, err := EncodeRecord(candidate)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := Verify(bytes.Join([][]byte{header, record}, nil)); !errors.Is(err, ErrCorrupt) {
				t.Fatalf("invalid segment verified: %v", err)
			}
		})
	}
}

func TestRecordHashIsCheckedAfterChecksum(t *testing.T) {
	logicalEvent := logical("event-1", 1, event.Digest{})
	record, err := EncodeRecord(logicalEvent)
	if err != nil {
		t.Fatal(err)
	}
	bodyLength := int(binary.BigEndian.Uint32(record[:4]))
	record[4+bodyLength-1] ^= 1
	checksum := crc32.Checksum(record[:4+bodyLength], crcTable)
	binary.BigEndian.PutUint32(record[4+bodyLength:], checksum)
	if _, _, err := DecodeRecord(record); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("changed event hash with valid checksum was accepted: %v", err)
	}
}

func TestSegmentRejectsDuplicateIDsAndSourceGaps(t *testing.T) {
	tests := []struct {
		name   string
		change func(*eventv2.Event)
	}{
		{"duplicate event ID", func(e *eventv2.Event) { e.EventID = "event-1" }},
		{"source gap", func(e *eventv2.Event) { e.SourceSequence = 3 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			header, err := EncodeHeader(Header{RunID: "run-1", SegmentNumber: 1, FirstRecorderSequence: 1})
			if err != nil {
				t.Fatal(err)
			}
			first := logical("event-1", 1, event.Digest{})
			firstHash, _ := eventv2.Hash(first)
			second := logical("event-2", 2, firstHash)
			test.change(&second)
			data := append([]byte(nil), header...)
			for _, candidate := range []eventv2.Event{first, second} {
				record, err := EncodeRecord(candidate)
				if err != nil {
					t.Fatal(err)
				}
				data = append(data, record...)
			}
			if _, _, err := Verify(data); !errors.Is(err, ErrCorrupt) {
				t.Fatalf("invalid segment verified: %v", err)
			}
		})
	}
}
