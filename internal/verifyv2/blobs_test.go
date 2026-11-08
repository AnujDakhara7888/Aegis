package verifyv2

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/eventv2"
)

// Exercise binary payloads around the streaming copy buffer and at the frozen
// payload limit. These generated stress inputs supplement permanent fixtures;
// they are not independent format vectors or blob-publication evidence.
func blobSetHistory(t *testing.T) ([]eventv2.Event, [][]byte) {
	t.Helper()
	fixture, _ := historyFixture(t)
	var payloads [][]byte
	for _, size := range []int{0, 1, 32767, 32768, 32769, event.MaxPayloadBytes} {
		payload := make([]byte, size)
		for i := range payload {
			payload[i] = byte(i*31 + i/251 + size)
		}
		payloads = append(payloads, payload)
	}
	// Absence, six distinct references, then a repeated maximum-sized reference.
	events := make([]eventv2.Event, len(payloads)+2)
	for i := range events {
		events[i] = fixture[0]
		events[i].EventID = fmt.Sprintf("blob-event-%d", i+1)
		events[i].ParentEventID = nil
		events[i].RecorderSequence = uint64(i + 1)
		events[i].SourceSequence = uint64(i + 1)
		events[i].PayloadHash, events[i].PayloadSize = nil, 0
		if i > 0 {
			payload := payloads[min(i-1, len(payloads)-1)]
			digest := event.Digest(sha256.Sum256(payload))
			events[i].PayloadHash, events[i].PayloadSize = &digest, uint64(len(payload))
		}
	}
	return events, payloads
}

func TestReferencedBlobSetBoundaries(t *testing.T) {
	events, payloads := blobSetHistory(t)
	for _, breaks := range []int{0, 0b0101010, 0b1111111} {
		t.Run(fmt.Sprintf("breaks-%07b", breaks), func(t *testing.T) {
			dir, wantIndex := writePartitionedHistory(t, events, breaks, false)
			paths := make([]string, len(payloads))
			for i, payload := range payloads {
				paths[i] = filepath.Join(dir, "blobs", "sha256", fmt.Sprintf("%x", sha256.Sum256(payload)))
				put(t, paths[i], payload)
			}
			// Neither a plausible cache nor invalid unreferenced content is authority.
			put(t, filepath.Join(dir, "index.json"), []byte(`{"event_count":0,"entries":[]}`))
			put(t, filepath.Join(dir, "blobs", "sha256", "orphan"), []byte("unreferenced"))
			before := snapshot(t, dir)
			report, err := Verify(dir, "run-1")
			must(t, err)
			if report.EventCount != uint64(len(events)) || report.ReferencedBlobCount != uint64(len(payloads)) ||
				report.TerminalHash != wantIndex.TerminalHash {
				t.Fatalf("incorrect multi-blob report: %+v", report)
			}
			index, err := BuildIndex(dir, "run-1")
			if err != nil || !reflect.DeepEqual(index, wantIndex) {
				t.Fatalf("blob verification changed index locations: %+v, %v", index, err)
			}
			tail, err := InspectTail(dir, "run-1")
			if err != nil || !reflect.DeepEqual(tail.Report, report) || tail.IncompleteTailBytes != 0 {
				t.Fatalf("complete multi-blob inspection disagrees: %+v, %v", tail, err)
			}
			if !reflect.DeepEqual(before, snapshot(t, dir)) {
				t.Fatal("successful multi-blob readers changed files")
			}

			finalPath := filepath.Join(dir, fmt.Sprintf("events-%06d.aegislog", len(report.Segments)))
			finalBytes, err := os.ReadFile(finalPath)
			must(t, err)
			fragmented := append(append([]byte(nil), finalBytes...), 0, 0, 0)
			put(t, finalPath, fragmented)
			before = snapshot(t, dir)
			tail, err = InspectTail(dir, "run-1")
			if err != nil || !reflect.DeepEqual(tail.Report, report) || tail.IncompleteTailBytes != 3 ||
				tail.FinalSegmentBytes != int64(len(finalBytes)) {
				t.Fatalf("fragment lost complete blob references: %+v, %v", tail, err)
			}
			if !reflect.DeepEqual(before, snapshot(t, dir)) {
				t.Fatal("tail inspection changed multi-blob files")
			}
			put(t, finalPath, finalBytes)

			for i, payload := range payloads {
				for _, damage := range []string{"missing", "same-size", "short", "long"} {
					if len(payload) == 0 && (damage == "same-size" || damage == "short") {
						continue // Empty bytes cannot be shortened or changed at equal size.
					}
					t.Run(fmt.Sprintf("size-%d/%s", len(payload), damage), func(t *testing.T) {
						defer put(t, paths[i], payload)
						switch damage {
						case "missing":
							must(t, os.Remove(paths[i]))
						case "same-size":
							changed := append([]byte(nil), payload...)
							changed[len(changed)-1] ^= 1
							put(t, paths[i], changed)
						case "short":
							put(t, paths[i], payload[:len(payload)-1])
						case "long":
							put(t, paths[i], append(append([]byte(nil), payload...), 0))
						}
						requireFailureUnchanged(t, dir, "run-1", ErrCorrupt)
						// The complete references remain mandatory beside a partial
						// final record, including the shared maximum-sized blob.
						put(t, finalPath, fragmented)
						defer put(t, finalPath, finalBytes)
						requireTailFailureUnchanged(t, dir, "run-1", ErrCorrupt)
					})
				}
			}
		})
	}
}
