package verifyv2

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/eventv2"
	"aegis.local/runtime/internal/segment"
)

// These generated stress images supplement, and never replace or regenerate,
// the independent permanent fixtures. Every over-limit complete record has a
// valid hash/checksum, so rejection must come from the segment limit.
func limitEvent(sequence uint64, previous event.Digest) eventv2.Event {
	return eventv2.Event{
		EncodingVersion: 2, SchemaVersion: 2, RunID: "run-1",
		EventID: fmt.Sprintf("event-%05d", sequence),
		Source:  event.SourceRecorder, SourceInstanceID: "recorder-1",
		SourceSequence: sequence, RecorderSequence: sequence,
		Kind: event.KindRunStarted, Phase: event.PhaseInstant,
		PolicyDecision: event.PolicyDecisionNone, SideEffectClass: event.SideEffectClassNone,
		ReplayBehavior: event.ReplayBehaviorUnspecified, PreviousEventHash: previous,
		Attributes: map[string]string{},
	}
}

func limitImage(t *testing.T, targetBytes, targetRecords int) ([]byte, []IndexEntry) {
	t.Helper()
	image, err := segment.EncodeHeader(segment.Header{
		RunID: "run-1", SegmentNumber: 1, FirstRecorderSequence: 1,
	})
	must(t, err)
	var previous event.Digest
	var entries []IndexEntry
	for sequence := uint64(1); targetBytes > len(image) || len(entries) < targetRecords; sequence++ {
		logical := limitEvent(sequence, previous)
		if targetBytes != 0 {
			// Fixed keys keep the encoding overhead constant as padding changes.
			for index := 0; index < 15; index++ {
				logical.Attributes[fmt.Sprintf("pad-%02d", index)] = ""
			}
			base, err := segment.EncodeRecord(logical)
			must(t, err)
			remaining := targetBytes - len(image)
			length := min(len(base)+60_000, remaining)
			if remaining > length && remaining-length < 2048 {
				length -= 2048 // Leave enough room for the final record's framing.
			}
			padding := length - len(base)
			if padding < 0 {
				t.Fatal("test image cannot fit a final valid record")
			}
			for index := 0; index < 15; index++ {
				count := min(padding, 4000)
				logical.Attributes[fmt.Sprintf("pad-%02d", index)] = strings.Repeat("x", count)
				padding -= count
			}
			if padding != 0 {
				t.Fatal("test padding exceeds valid attribute limits")
			}
		}
		framed, err := segment.EncodeRecord(logical)
		must(t, err)
		previous, err = eventv2.Hash(logical)
		must(t, err)
		entries = append(entries, IndexEntry{
			Sequence: sequence, EventID: logical.EventID, SegmentNumber: 1,
			Offset: int64(len(image)), Length: int64(len(framed)), EventHash: previous,
		})
		image = append(image, framed...)
	}
	if targetBytes != 0 && len(image) != targetBytes || targetRecords != 0 && len(entries) != targetRecords {
		t.Fatal("generated test image missed its requested boundary")
	}
	return image, entries
}

func TestReaderSegmentLimits(t *testing.T) {
	for _, name := range []string{"bytes", "records"} {
		t.Run(name, func(t *testing.T) {
			byteLimit, recordLimit := 0, 0
			if name == "bytes" {
				byteLimit = segment.MaxSegmentBytes
			} else {
				recordLimit = segment.MaxSegmentRecords
			}
			image, entries := limitImage(t, byteLimit, recordLimit)
			dir := t.TempDir()
			path := filepath.Join(dir, "events-000001.aegislog")
			put(t, path, image)
			before := snapshot(t, dir)
			report, err := Verify(dir, "run-1")
			must(t, err)
			index, err := BuildIndex(dir, "run-1")
			must(t, err)
			tail, err := InspectTail(dir, "run-1")
			must(t, err)
			if report.EventCount != uint64(len(entries)) || report.TerminalHash != entries[len(entries)-1].EventHash ||
				!reflect.DeepEqual(index.Entries, entries) || !reflect.DeepEqual(tail.Report, report) ||
				tail.FinalSegmentBytes != int64(len(image)) || tail.IncompleteTailBytes != 0 {
				t.Fatal("exact limit changed verified history, index locations or tail boundary")
			}
			if !reflect.DeepEqual(snapshot(t, dir), before) {
				t.Fatal("exact-limit reads changed filesystem state")
			}

			// A missing final CRC byte is still an inspectable incomplete record
			// when both the byte and complete-record counts remain within bounds.
			put(t, path, image[:len(image)-1])
			requireFailureUnchanged(t, dir, "run-1", ErrTruncated)
			before = snapshot(t, dir)
			tail, err = InspectTail(dir, "run-1")
			must(t, err)
			last := entries[len(entries)-1]
			if tail.FinalSegmentBytes != last.Offset || tail.IncompleteTailBytes != last.Length-1 ||
				tail.Report.EventCount != uint64(len(entries)-1) ||
				tail.Report.TerminalHash != entries[len(entries)-2].EventHash {
				t.Fatal("limit-adjacent truncation returned incorrect retained history")
			}
			if !reflect.DeepEqual(snapshot(t, dir), before) {
				t.Fatal("limit-adjacent inspection changed filesystem state")
			}

			// A full segment can be followed by a correctly linked new segment.
			put(t, path, image)
			nextHeader, err := segment.EncodeHeader(segment.Header{
				RunID: "run-1", SegmentNumber: 2, FirstRecorderSequence: uint64(len(entries) + 1),
				PreviousEventHash: last.EventHash,
			})
			must(t, err)
			next := limitEvent(uint64(len(entries)+1), last.EventHash)
			nextFrame, err := segment.EncodeRecord(next)
			must(t, err)
			put(t, filepath.Join(dir, "events-000002.aegislog"), append(nextHeader, nextFrame...))
			nextHash, err := eventv2.Hash(next)
			must(t, err)
			index, err = BuildIndex(dir, "run-1")
			must(t, err)
			wantNext := IndexEntry{
				Sequence: next.RecorderSequence, EventID: next.EventID, SegmentNumber: 2,
				Offset: int64(len(nextHeader)), Length: int64(len(nextFrame)), EventHash: nextHash,
			}
			if !reflect.DeepEqual(index.Entries, append(entries, wantNext)) || index.TerminalHash != nextHash {
				t.Fatal("segment boundary lost sequence, source continuity, hash or local index offset")
			}

			for _, complete := range []bool{false, true} {
				t.Run(fmt.Sprintf("over-limit-complete-%t", complete), func(t *testing.T) {
					candidate := append([]byte(nil), image...)
					if !complete {
						candidate = append(candidate, nextFrame[0])
					} else if name == "records" {
						candidate = append(candidate, nextFrame...)
					} else {
						candidate, _ = limitImage(t, segment.MaxSegmentBytes+1, 0)
					}
					images := [][]byte{candidate}
					if verified, err := segment.VerifyRun("run-1", images); !errors.Is(err, ErrCorrupt) || verified != nil {
						t.Fatalf("over-limit image accepted or partial run returned: %v", err)
					}
					if got, err := segment.InspectTail("run-1", images); !errors.Is(err, ErrCorrupt) ||
						!reflect.DeepEqual(got, segment.TailInspection{}) {
						t.Fatalf("over-limit image hidden by tail inspection: %v", err)
					}
					badDir := t.TempDir()
					put(t, filepath.Join(badDir, "events-000001.aegislog"), candidate)
					requireFailureUnchanged(t, badDir, "run-1", ErrCorrupt)
				})
			}
		})
	}
}
