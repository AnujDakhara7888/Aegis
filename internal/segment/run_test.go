package segment

import (
	"bytes"
	"errors"
	"testing"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/eventv2"
)

// Recompute hashes and checksums after edits so semantic rejection cannot be
// explained by an incidental checksum mismatch.
func runImages(t *testing.T, events []eventv2.Event) [][]byte {
	t.Helper()
	var previous event.Digest
	var images [][]byte
	for index, logical := range events {
		logical.PreviousEventHash = previous
		header, err := EncodeHeader(Header{RunID: "run-1", SegmentNumber: uint32(index + 1),
			FirstRecorderSequence: uint64(index + 1), PreviousEventHash: previous})
		if err != nil {
			t.Fatal(err)
		}
		record, err := EncodeRecord(logical)
		if err != nil {
			t.Fatal(err)
		}
		images = append(images, append(header, record...))
		previous, err = eventv2.Hash(logical)
		if err != nil {
			t.Fatal(err)
		}
	}
	return images
}

func runEvents() []eventv2.Event {
	first := logical("event-1", 1, event.Digest{})
	second := logical("event-2", 2, event.Digest{})
	second.ParentEventID = pointer("event-1")
	second.Source = event.SourceAuditReader
	second.SourceInstanceID = "reader-1"
	second.SourceSequence = 1
	third := logical("event-3", 3, event.Digest{})
	third.ParentEventID = pointer("event-1")
	third.SourceSequence = 2
	return []eventv2.Event{first, second, third}
}

func changeHeader(t *testing.T, data []byte, change func(*Header)) []byte {
	t.Helper()
	header, length, err := DecodeHeader(data)
	if err != nil {
		t.Fatal(err)
	}
	change(&header)
	encoded, err := EncodeHeader(header)
	if err != nil {
		t.Fatal(err)
	}
	return append(encoded, data[length:]...)
}

func TestVerifyRunPreservesImagesAndSegmentOffsets(t *testing.T) {
	images := runImages(t, runEvents())
	before := make([][]byte, len(images))
	for index, image := range images {
		before[index] = bytes.Clone(image)
	}
	verified, err := VerifyRun("run-1", images)
	if err != nil || len(verified) != 3 {
		t.Fatalf("valid run failed: %v", err)
	}
	for index, image := range images {
		if !bytes.Equal(image, before[index]) {
			t.Fatal("verification changed an image")
		}
		record := verified[index].Records[0]
		if _, _, err := DecodeRecord(image[record.Offset : record.Offset+record.Length]); err != nil {
			t.Fatalf("invalid segment-local index offset: %v", err)
		}
	}
}

func TestVerifyRunRejectsCrossSegmentSemanticChanges(t *testing.T) {
	tests := []struct {
		name   string
		change func([]eventv2.Event)
	}{
		{"duplicate ID", func(e []eventv2.Event) {
			e[2].EventID = e[0].EventID
			e[2].ParentEventID = nil
		}},
		{"missing parent", func(e []eventv2.Event) { e[1].ParentEventID = pointer("absent") }},
		{"forward parent", func(e []eventv2.Event) { e[0].ParentEventID = pointer("event-3") }},
		{"source gap after interleaving", func(e []eventv2.Event) { e[2].SourceSequence = 3 }},
		{"source rollback", func(e []eventv2.Event) { e[2].SourceSequence = 1 }},
		{"new source starts late", func(e []eventv2.Event) { e[1].SourceSequence = 9 }},
		{"recorder gap", func(e []eventv2.Event) { e[1].RecorderSequence = 3 }},
		{"wrong run", func(e []eventv2.Event) { e[1].RunID = "run-2" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			events := runEvents()
			test.change(events)
			if result, err := VerifyRun("run-1", runImages(t, events)); !errors.Is(err, ErrCorrupt) || result != nil {
				t.Fatalf("invalid run accepted or partial result returned: %v", err)
			}
		})
	}
}

func TestVerifyRunSourceIdentityIncludesEnumAndLifetime(t *testing.T) {
	for _, newSource := range []bool{false, true} {
		events := runEvents()
		if newSource {
			events[1].SourceInstanceID = events[0].SourceInstanceID
		} else {
			events[1].Source = events[0].Source
		}
		if _, err := VerifyRun("run-1", runImages(t, events)); err != nil {
			t.Fatalf("distinct source identity rejected: %v", err)
		}
	}
}

func TestVerifyRunRejectsIndividuallyValidDisconnectedSegments(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Header)
	}{
		{"wrong next sequence", func(h *Header) { h.FirstRecorderSequence++ }},
		{"wrong next hash", func(h *Header) { h.PreviousEventHash[0] ^= 1 }},
		{"wrong next number", func(h *Header) { h.SegmentNumber++ }},
		{"wrong run binding", func(h *Header) { h.RunID = "run-2" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			images := runImages(t, runEvents())
			_, records, err := Verify(images[2])
			if err != nil {
				t.Fatal(err)
			}
			header := Header{RunID: "run-1", SegmentNumber: 4, FirstRecorderSequence: 4,
				PreviousEventHash: records[0].EventHash}
			test.change(&header)
			encoded, err := EncodeHeader(header)
			if err != nil {
				t.Fatal(err)
			}
			images = append(images, encoded)
			for _, image := range images {
				if _, _, err := Verify(image); err != nil {
					t.Fatalf("test requires individually valid segments: %v", err)
				}
			}
			if result, err := VerifyRun("run-1", images); !errors.Is(err, ErrCorrupt) || result != nil {
				t.Fatalf("disconnected segments accepted: %v", err)
			}
		})
	}
}

func TestVerifyRunRejectsMissingReorderedAndReboundSegments(t *testing.T) {
	tests := []struct {
		name   string
		change func([][]byte) [][]byte
	}{
		{"missing first", func(i [][]byte) [][]byte { return i[1:] }},
		{"missing middle", func(i [][]byte) [][]byte { return [][]byte{i[0], i[2]} }},
		{"reorder", func(i [][]byte) [][]byte { return [][]byte{i[1], i[0], i[2]} }},
		{"duplicate", func(i [][]byte) [][]byte { return [][]byte{i[0], i[0]} }},
		{"number gap", func(i [][]byte) [][]byte {
			i[1] = changeHeader(t, i[1], func(h *Header) { h.SegmentNumber = 3 })
			return i
		}},
		{"boundary sequence", func(i [][]byte) [][]byte {
			i[1] = changeHeader(t, i[1], func(h *Header) { h.FirstRecorderSequence++ })
			return i
		}},
		{"boundary hash", func(i [][]byte) [][]byte {
			i[1] = changeHeader(t, i[1], func(h *Header) { h.PreviousEventHash[0] ^= 1 })
			return i
		}},
		{"initial sequence", func(i [][]byte) [][]byte {
			i[0] = changeHeader(t, i[0], func(h *Header) { h.FirstRecorderSequence = 2 })
			return i
		}},
		{"initial hash", func(i [][]byte) [][]byte {
			i[0] = changeHeader(t, i[0], func(h *Header) { h.PreviousEventHash[0] = 1 })
			return i
		}},
		{"empty nonterminal", func(i [][]byte) [][]byte {
			_, n, _ := DecodeHeader(i[1])
			i[1] = i[1][:n]
			return i
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if result, err := VerifyRun("run-1", test.change(runImages(t, runEvents()))); !errors.Is(err, ErrCorrupt) || result != nil {
				t.Fatalf("invalid segment list accepted: %v", err)
			}
		})
	}
	for _, runID := range []string{"../run", "run-2"} {
		if _, err := VerifyRun(runID, runImages(t, runEvents())); !errors.Is(err, ErrCorrupt) {
			t.Fatalf("invalid expected run ID accepted: %v", err)
		}
	}
	if _, err := VerifyRun("run-1", nil); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("missing initial segment accepted: %v", err)
	}
}

func TestVerifyRunTailClassificationAndNoRepair(t *testing.T) {
	for _, last := range []bool{false, true} {
		images := runImages(t, runEvents())
		index := 0
		want := ErrCorrupt
		if last {
			index = len(images) - 1
			want = ErrTruncated
		}
		images[index] = images[index][:len(images[index])-1]
		before := bytes.Clone(images[index])
		if result, err := VerifyRun("run-1", images); !errors.Is(err, want) || result != nil {
			t.Fatalf("incorrect truncation classification: %v", err)
		}
		if !bytes.Equal(before, images[index]) {
			t.Fatal("verification repaired an image")
		}
	}
	images := runImages(t, runEvents())
	images[2][len(images[2])-1] ^= 1
	if _, err := VerifyRun("run-1", images); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("complete invalid final record classified as repairable: %v", err)
	}
	// Structural verification alone cannot detect deletion of a valid suffix.
	if _, err := VerifyRun("run-1", images[:1]); err != nil {
		t.Fatalf("valid prefix rejected without a supplied terminal anchor: %v", err)
	}
}

func TestEverySegmentTruncationBoundary(t *testing.T) {
	data, _ := buildSegment(t)
	_, headerEnd, _ := DecodeHeader(data)
	_, firstLength, _ := DecodeRecord(data[headerEnd:])
	for end := 0; end < len(data); end++ {
		_, _, err := Verify(data[:end])
		if end == headerEnd || end == headerEnd+firstLength {
			if err != nil {
				t.Fatalf("valid prefix rejected at %d: %v", end, err)
			}
		} else if !errors.Is(err, ErrTruncated) {
			t.Fatalf("cut at %d not classified as truncated: %v", end, err)
		}
	}
}

func TestVerifyRunCorruptionPrecedesTruncatedTail(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func([]eventv2.Event)
	}{
		{"missing parent", func(e []eventv2.Event) { e[2].ParentEventID = pointer("missing") }},
		{"duplicate ID", func(e []eventv2.Event) { e[2].EventID = e[1].EventID }},
		{"source gap", func(e []eventv2.Event) { e[2].SourceSequence = 3 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			events := runEvents()
			test.change(events)
			images := runImages(t, events)
			images[2] = append(images[2], 0, 0, 0)
			before := cloneImages(images)
			if result, err := VerifyRun("run-1", images); !errors.Is(err, ErrCorrupt) || result != nil {
				t.Fatalf("complete corruption hidden by partial suffix: %v", err)
			}
			for index := range images {
				if !bytes.Equal(images[index], before[index]) {
					t.Fatal("verification changed corrupt input")
				}
			}
		})
	}
}
