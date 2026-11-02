package segment

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/eventv2"
)

// Expected retained boundaries come from permanent independent fixture offsets,
// not from the parser being tested. Exercise every possible byte cut.
func TestInspectTailPermanentFixtureCuts(t *testing.T) {
	paths, err := filepath.Glob("../../testdata/segment-v2/*.json")
	if err != nil || len(paths) != 3 {
		t.Fatalf("permanent fixtures missing: %v", err)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var fixture segmentFixture
		if err := json.Unmarshal(data, &fixture); err != nil {
			t.Fatal(err)
		}
		if fixture.Scope != "run" {
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			var images [][]byte
			for _, vector := range fixture.Segments {
				image := fixtureBytes(t, vector.SegmentHex)
				images = append(images, image)
				headerEnd := len(fixtureBytes(t, vector.HeaderHex))
				for cut := 0; cut <= len(image); cut++ {
					images[len(images)-1] = image[:cut]
					before := cloneImages(images)
					got, err := InspectTail(vector.Header.RunID, images)
					if !reflect.DeepEqual(before, images) {
						t.Fatal("inspection changed input images")
					}
					if cut < headerEnd {
						if !errors.Is(err, ErrTruncated) || !reflect.DeepEqual(got, TailInspection{}) {
							t.Fatalf("cut %d: incomplete header accepted: %v", cut, err)
						}
						continue
					}
					wantBoundary, wantRecords := headerEnd, 0
					for _, record := range vector.Records {
						end := int(record.Offset + record.Length)
						if end <= cut {
							wantBoundary, wantRecords = end, wantRecords+1
						}
					}
					if err != nil || got.FinalSegmentBytes != int64(wantBoundary) ||
						got.IncompleteTailBytes != int64(cut-wantBoundary) || len(got.Segments) != len(images) {
						t.Fatalf("cut %d: incorrect retained boundary: %+v, %v", cut, got, err)
					}
					last := got.Segments[len(got.Segments)-1]
					if last.Header != Header(vector.Header) || len(last.Records) != wantRecords {
						t.Fatalf("cut %d: retained records/header changed", cut)
					}
					for index, record := range last.Records {
						want := vector.Records[index]
						if !reflect.DeepEqual(record.Event, want.Event) || record.EventHash != want.EventHash ||
							record.Offset != want.Offset || record.Length != want.Length {
							t.Fatalf("cut %d: retained record %d changed", cut, index)
						}
					}
				}
				images[len(images)-1] = image
			}
		})
	}
}

func cloneImages(images [][]byte) [][]byte {
	result := make([][]byte, len(images))
	for index, image := range images {
		result[index] = bytes.Clone(image)
	}
	return result
}

func TestInspectTailRejectsCorruptionWithoutPartialResults(t *testing.T) {
	tests := []struct {
		name   string
		change func([][]byte) [][]byte
	}{
		{"no segments", func(i [][]byte) [][]byte { return nil }},
		{"nonterminal truncation", func(i [][]byte) [][]byte { i[0] = i[0][:len(i[0])-1]; return i }},
		{"complete invalid final CRC", func(i [][]byte) [][]byte { i[2][len(i[2])-1] ^= 1; return i }},
		{"bad record before partial suffix", func(i [][]byte) [][]byte {
			i[2][len(i[2])-1] ^= 1
			i[2] = append(i[2], 0)
			return i
		}},
		{"invalid length is not truncation", func(i [][]byte) [][]byte {
			i[2] = append(i[2], 0, 0, 0, 0)
			return i
		}},
		{"oversized image", func(i [][]byte) [][]byte {
			i[2] = append(i[2], make([]byte, MaxSegmentBytes+1-len(i[2]))...)
			return i
		}},
		{"header corruption", func(i [][]byte) [][]byte { i[2][0] ^= 1; return i }},
		{"boundary mismatch before partial suffix", func(i [][]byte) [][]byte {
			i[2] = changeHeader(t, i[2], func(h *Header) { h.PreviousEventHash[0] ^= 1 })
			i[2] = i[2][:len(i[2])-1]
			return i
		}},
		{"source gap before partial suffix", func(i [][]byte) [][]byte {
			events := runEvents()
			events[1].SourceSequence = 2
			i = runImages(t, events)
			i[2] = i[2][:len(i[2])-1]
			return i
		}},
		{"missing parent before partial suffix", func(i [][]byte) [][]byte {
			events := runEvents()
			events[1].ParentEventID = pointer("missing")
			i = runImages(t, events)
			i[2] = i[2][:len(i[2])-1]
			return i
		}},
		{"duplicate ID before partial suffix", func(i [][]byte) [][]byte {
			events := runEvents()
			events[1].EventID = events[0].EventID
			events[1].ParentEventID = nil
			i = runImages(t, events)
			i[2] = i[2][:len(i[2])-1]
			return i
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			images := test.change(runImages(t, runEvents()))
			before := cloneImages(images)
			got, err := InspectTail("run-1", images)
			if !errors.Is(err, ErrCorrupt) || !reflect.DeepEqual(got, TailInspection{}) {
				t.Fatalf("corruption accepted or partial result returned: %+v, %v", got, err)
			}
			// nil and empty outer slices represent the same absent input here.
			if len(images) != 0 && !reflect.DeepEqual(images, before) {
				t.Fatal("inspection changed corrupt input")
			}
		})
	}
	for _, runID := range []string{"../bad", "another-run"} {
		if got, err := InspectTail(runID, runImages(t, runEvents())); !errors.Is(err, ErrCorrupt) ||
			!reflect.DeepEqual(got, TailInspection{}) {
			t.Fatalf("invalid expected run binding accepted: %v", err)
		}
	}
}

func TestInspectTailRecordLimitCannotBeHiddenByTruncation(t *testing.T) {
	header, err := EncodeHeader(Header{RunID: "run-1", SegmentNumber: 1, FirstRecorderSequence: 1})
	if err != nil {
		t.Fatal(err)
	}
	image := header
	var previous event.Digest
	for sequence := uint64(1); sequence <= MaxSegmentRecords; sequence++ {
		logical := logical("event-"+strconv.FormatUint(sequence, 10), sequence, previous)
		framed, err := EncodeRecord(logical)
		if err != nil {
			t.Fatal(err)
		}
		image = append(image, framed...)
		previous, err = eventv2.Hash(logical)
		if err != nil {
			t.Fatal(err)
		}
	}
	if got, err := InspectTail("run-1", [][]byte{image}); err != nil || got.IncompleteTailBytes != 0 ||
		len(got.Segments[0].Records) != MaxSegmentRecords {
		t.Fatalf("exact record limit rejected: %v", err)
	}
	image = append(image, 0)
	if got, err := InspectTail("run-1", [][]byte{image}); !errors.Is(err, ErrCorrupt) ||
		!reflect.DeepEqual(got, TailInspection{}) {
		t.Fatalf("over-limit fragment accepted: %v", err)
	}
}

func TestInspectTailValidSuffixDeletionStillUnanchored(t *testing.T) {
	images := runImages(t, runEvents())
	got, err := InspectTail("run-1", images[:1])
	if err != nil || got.IncompleteTailBytes != 0 || len(got.Segments) != 1 {
		t.Fatalf("valid prefix requires an external anchor to reject: %v", err)
	}
}

func TestInspectTailChecksCompleteFinalRecordSemantics(t *testing.T) {
	for _, change := range []func([]eventv2.Event){
		func(e []eventv2.Event) { e[2].SourceSequence++ },
		func(e []eventv2.Event) { e[2].ParentEventID = pointer("missing") },
		func(e []eventv2.Event) { e[2].EventID = e[0].EventID; e[2].ParentEventID = nil },
	} {
		events := runEvents()
		change(events)
		images := runImages(t, events)
		images[2] = append(images[2], 0)
		if got, err := InspectTail("run-1", images); !errors.Is(err, ErrCorrupt) ||
			!reflect.DeepEqual(got, TailInspection{}) {
			t.Fatalf("complete invalid retained event accepted: %v", err)
		}
	}
}
