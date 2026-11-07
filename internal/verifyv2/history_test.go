package verifyv2

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/eventv2"
	"aegis.local/runtime/internal/segment"
)

func historyFixture(t *testing.T) ([]eventv2.Event, []event.Digest) {
	t.Helper()
	data, err := os.ReadFile("../../testdata/segment-v2/02-linked-run.json")
	must(t, err)
	var fixture struct {
		Segments []struct {
			Records []struct {
				Event eventv2.Event `json:"event"`
				Hash  event.Digest  `json:"event_hash"`
			} `json:"records"`
		} `json:"segments"`
	}
	must(t, json.Unmarshal(data, &fixture))
	var events []eventv2.Event
	var hashes []event.Digest
	for _, image := range fixture.Segments {
		for _, record := range image.Records {
			events = append(events, record.Event)
			hashes = append(hashes, record.Hash)
		}
	}
	if len(events) != 3 {
		t.Fatal("expected three permanent fixture events")
	}
	return events, hashes
}

// Each bit selects a segment break after that event. Recompute every predecessor,
// hash and CRC so failures test logical history rather than damaged framing.
// Generated layouts supplement, and never replace, the permanent fixture bytes.
func writePartitionedHistory(t *testing.T, events []eventv2.Event, breaks int, fragment bool) (string, Index) {
	t.Helper()
	dir := t.TempDir()
	want := Index{SchemaVersion: 2, RunID: "run-1", Entries: []IndexEntry{}}
	var image []byte
	var previous event.Digest
	var number uint32
	for index, logical := range events {
		if index == 0 || breaks&(1<<(index-1)) != 0 {
			if index != 0 {
				put(t, filepath.Join(dir, fmt.Sprintf("events-%06d.aegislog", number)), image)
			}
			number++
			var err error
			image, err = segment.EncodeHeader(segment.Header{RunID: "run-1", SegmentNumber: number,
				FirstRecorderSequence: uint64(index + 1), PreviousEventHash: previous})
			must(t, err)
		}
		logical.PreviousEventHash = previous
		framed, err := segment.EncodeRecord(logical)
		must(t, err)
		// Even the deliberately invalid histories contain independently decodable
		// complete records with matching canonical hashes and frame checksums.
		record, length, err := segment.DecodeRecord(framed)
		if err != nil || length != len(framed) {
			t.Fatalf("test requires intact frames: %v", err)
		}
		want.Entries = append(want.Entries, IndexEntry{Sequence: logical.RecorderSequence,
			EventID: logical.EventID, SegmentNumber: number, Offset: int64(len(image)),
			Length: int64(len(framed)), EventHash: record.EventHash})
		image = append(image, framed...)
		previous = record.EventHash
	}
	if fragment {
		image = append(image, 0, 0, 0) // Incomplete next length, after all complete events.
	}
	put(t, filepath.Join(dir, fmt.Sprintf("events-%06d.aegislog", number)), image)
	put(t, filepath.Join(dir, "blobs", "sha256", fmt.Sprintf("%x", sha256.Sum256(nil))), nil)
	want.EventCount, want.TerminalHash = uint64(len(events)), previous
	return dir, want
}

func TestHistoryPartitionInvariance(t *testing.T) {
	for breaks := 0; breaks < 4; breaks++ {
		t.Run(fmt.Sprintf("breaks-%02b", breaks), func(t *testing.T) {
			events, hashes := historyFixture(t)
			dir, want := writePartitionedHistory(t, events, breaks, false)
			before := snapshot(t, dir)
			report, err := Verify(dir, "run-1")
			must(t, err)
			var gotEvents []eventv2.Event
			var gotHashes []event.Digest
			for _, image := range report.Segments {
				for _, record := range image.Records {
					gotEvents = append(gotEvents, record.Event)
					gotHashes = append(gotHashes, record.EventHash)
				}
			}
			if !reflect.DeepEqual(gotEvents, events) || !reflect.DeepEqual(gotHashes, hashes) ||
				report.EventCount != 3 || report.ReferencedBlobCount != 1 || report.TerminalHash != hashes[2] {
				t.Fatal("segment partition changed permanent logical history")
			}
			index, err := BuildIndex(dir, "run-1")
			if err != nil || !reflect.DeepEqual(index, want) {
				t.Fatalf("incorrect partition-local index: %+v, %v", index, err)
			}
			tail, err := InspectTail(dir, "run-1")
			if err != nil || !reflect.DeepEqual(tail.Report, report) || tail.IncompleteTailBytes != 0 {
				t.Fatalf("complete inspection disagrees with verification: %v", err)
			}
			if !reflect.DeepEqual(snapshot(t, dir), before) {
				t.Fatal("successful readers changed history")
			}
		})
	}
}

func TestHistoryFailuresAcrossPartitions(t *testing.T) {
	tests := []struct {
		name   string
		change func([]eventv2.Event)
	}{
		{"duplicate ID", func(e []eventv2.Event) { e[2].EventID = e[1].EventID }},
		{"missing parent", func(e []eventv2.Event) { missing := "missing"; e[2].ParentEventID = &missing }},
		{"forward parent", func(e []eventv2.Event) { e[0].ParentEventID = &e[2].EventID }},
		{"source gap", func(e []eventv2.Event) { e[2].SourceSequence = 3 }},
		{"source rollback", func(e []eventv2.Event) { e[2].SourceSequence = 1 }},
		{"new source starts late", func(e []eventv2.Event) { e[1].SourceSequence = 2 }},
		{"new lifetime starts late", func(e []eventv2.Event) { e[2].SourceInstanceID = "recorder-2" }},
		{"recorder gap", func(e []eventv2.Event) { e[1].RecorderSequence = 4 }},
		{"wrong run", func(e []eventv2.Event) { e[1].RunID = "run-2" }},
	}
	for _, test := range tests {
		for breaks := 0; breaks < 4; breaks++ {
			for _, fragment := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/breaks-%02b/fragment-%v", test.name, breaks, fragment), func(t *testing.T) {
					events, _ := historyFixture(t)
					test.change(events)
					dir, _ := writePartitionedHistory(t, events, breaks, fragment)
					// A plausible cache claiming an empty run cannot hide authority.
					cache, err := json.Marshal(Index{SchemaVersion: 2, RunID: "run-1", Entries: []IndexEntry{}})
					must(t, err)
					put(t, filepath.Join(dir, "index.json"), cache)
					requireFailureUnchanged(t, dir, "run-1", ErrCorrupt)
				})
			}
		}
	}
}

func TestHistorySourceIdentityAcrossPartitions(t *testing.T) {
	for _, change := range []string{"shared instance different enum", "shared enum different instance", "new lifetime"} {
		for breaks := 0; breaks < 4; breaks++ {
			t.Run(fmt.Sprintf("%s/breaks-%02b", change, breaks), func(t *testing.T) {
				events, _ := historyFixture(t)
				switch change {
				case "shared instance different enum":
					events[1].SourceInstanceID = events[0].SourceInstanceID
				case "shared enum different instance":
					events[1].Source = events[0].Source
				case "new lifetime":
					events[2].SourceInstanceID = "recorder-2"
					events[2].SourceSequence = 1
				}
				dir, want := writePartitionedHistory(t, events, breaks, false)
				before := snapshot(t, dir)
				index, err := BuildIndex(dir, "run-1")
				if err != nil || !reflect.DeepEqual(index, want) {
					t.Fatalf("distinct source identity rejected: %v", err)
				}
				if !reflect.DeepEqual(snapshot(t, dir), before) {
					t.Fatal("source identity verification changed history")
				}
			})
		}
	}
}
