package verifyv2

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/segment"
)

func TestIndexMatchesIndependentFixtureLocations(t *testing.T) {
	for _, name := range []string{"01-empty-run.json", "02-linked-run.json"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("../../testdata/segment-v2", name))
			must(t, err)
			// Expected positions and hashes come from the permanent independent
			// Python fixtures, never from Go's verifier or encoder.
			var fixture struct {
				Segments []struct {
					Header struct {
						Number uint32 `json:"segment_number"`
					} `json:"header"`
					Records []struct {
						Event struct {
							ID       string `json:"event_id"`
							Sequence uint64 `json:"recorder_sequence"`
						} `json:"event"`
						Hash   event.Digest `json:"event_hash"`
						Offset int64        `json:"offset"`
						Length int64        `json:"length"`
					} `json:"records"`
					Hex string `json:"segment_hex"`
				} `json:"segments"`
			}
			must(t, json.Unmarshal(data, &fixture))
			dir := t.TempDir()
			want := Index{SchemaVersion: 2, RunID: "run-1", Entries: []IndexEntry{}}
			images := make(map[uint32][]byte)
			for _, image := range fixture.Segments {
				data, err := hex.DecodeString(image.Hex)
				must(t, err)
				images[image.Header.Number] = data
				put(t, filepath.Join(dir, fmt.Sprintf("events-%06d.aegislog", image.Header.Number)), data)
				for _, record := range image.Records {
					want.Entries = append(want.Entries, IndexEntry{
						Sequence: record.Event.Sequence, EventID: record.Event.ID,
						SegmentNumber: image.Header.Number, Offset: record.Offset,
						Length: record.Length, EventHash: record.Hash,
					})
					want.EventCount++
					want.TerminalHash = record.Hash
				}
			}
			if name == "02-linked-run.json" {
				put(t, filepath.Join(dir, "blobs", "sha256", fmt.Sprintf("%x", sha256.Sum256(nil))), nil)
			}
			before := snapshot(t, dir)
			got, err := BuildIndex(dir, "run-1")
			must(t, err)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("index differs from independent fixture: got %+v, want %+v", got, want)
			}
			for _, entry := range got.Entries {
				image := images[entry.SegmentNumber]
				record, length, err := segment.DecodeRecord(image[entry.Offset : entry.Offset+entry.Length])
				if err != nil || int64(length) != entry.Length || record.Event.EventID != entry.EventID ||
					record.Event.RecorderSequence != entry.Sequence || record.EventHash != entry.EventHash {
					t.Fatalf("indexed slice does not locate exactly one expected frame: %+v, %v", entry, err)
				}
			}
			encoded, err := json.Marshal(got)
			must(t, err)
			if name == "01-empty-run.json" {
				wantJSON := `{"schema_version":2,"run_id":"run-1","event_count":0,"terminal_event_hash":"0000000000000000000000000000000000000000000000000000000000000000","entries":[]}`
				if string(encoded) != wantJSON {
					t.Fatalf("unexpected empty index encoding: %s", encoded)
				}
			}
			// Caller mutation cannot poison a subsequent rebuild.
			if len(got.Entries) != 0 {
				got.Entries[0].EventID = "forged"
				got.Entries[0].Offset = 0
			}
			rebuilt, err := BuildIndex(dir, "run-1")
			must(t, err)
			reencoded, err := json.Marshal(rebuilt)
			must(t, err)
			if !bytes.Equal(encoded, reencoded) {
				t.Fatal("rebuild did not reproduce deterministic index bytes")
			}
			if !reflect.DeepEqual(before, snapshot(t, dir)) {
				t.Fatal("index build changed filesystem state")
			}
		})
	}
}

func TestIndexIgnoresExistingCache(t *testing.T) {
	dir, _ := linkedRun(t, []byte("payload"), nil)
	want, err := BuildIndex(dir, "run-1")
	must(t, err)
	path := filepath.Join(dir, "index.json")
	for _, kind := range []string{"malformed", "forged", "directory", "dangling symlink", "external symlink", "absent"} {
		t.Run(kind, func(t *testing.T) {
			must(t, os.RemoveAll(path))
			switch kind {
			case "malformed":
				put(t, path, []byte("not JSON"))
			case "forged":
				poisoned := want
				poisoned.Entries = []IndexEntry{{Sequence: 99, EventID: "invented", Offset: -1}}
				data, err := json.Marshal(poisoned)
				must(t, err)
				put(t, path, data)
			case "directory":
				must(t, os.Mkdir(path, 0o700))
			case "dangling symlink":
				must(t, os.Symlink("missing", path))
			case "external symlink":
				target := filepath.Join(t.TempDir(), "outside")
				put(t, target, []byte("untrusted cache"))
				must(t, os.Symlink(target, path))
			}
			before := snapshot(t, dir)
			got, err := BuildIndex(dir, "run-1")
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("cache affected rebuild: %+v, %v", got, err)
			}
			if !reflect.DeepEqual(before, snapshot(t, dir)) {
				t.Fatal("cache was changed during rebuild")
			}
		})
	}
}

func TestIndexIncludesEmptyFinalSegmentWithoutInventingEvents(t *testing.T) {
	dir, _ := linkedRun(t, nil, nil)
	want, err := BuildIndex(dir, "run-1")
	must(t, err)
	header, err := segment.EncodeHeader(segment.Header{
		RunID: "run-1", SegmentNumber: 3, FirstRecorderSequence: 3, PreviousEventHash: want.TerminalHash,
	})
	must(t, err)
	put(t, filepath.Join(dir, "events-000003.aegislog"), header)
	got, err := BuildIndex(dir, "run-1")
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("empty final segment altered event index: %+v, %v", got, err)
	}
}

func TestCachedTerminalHashCannotAuthenticateDeletedSuffix(t *testing.T) {
	dir, _ := linkedRun(t, nil, nil)
	old, err := BuildIndex(dir, "run-1")
	must(t, err)
	data, err := json.Marshal(old)
	must(t, err)
	put(t, filepath.Join(dir, "index.json"), data)
	must(t, os.Remove(filepath.Join(dir, "events-000002.aegislog")))
	got, err := BuildIndex(dir, "run-1")
	if err != nil || got.EventCount != 1 || len(got.Entries) != 1 || got.TerminalHash == old.TerminalHash {
		t.Fatalf("rebuild must describe only the remaining unauthenticated prefix: %+v, %v", got, err)
	}
}

func TestValidCachedIndexCannotHideChangedBlob(t *testing.T) {
	dir, digest := linkedRun(t, []byte("payload"), nil)
	index, err := BuildIndex(dir, "run-1")
	must(t, err)
	data, err := json.Marshal(index)
	must(t, err)
	put(t, filepath.Join(dir, "index.json"), data)
	put(t, filepath.Join(dir, "blobs", "sha256", digest.String()), []byte("PAYLOAD"))
	before := snapshot(t, dir)
	got, err := BuildIndex(dir, "run-1")
	if !errors.Is(err, ErrCorrupt) || !reflect.DeepEqual(got, Index{}) {
		t.Fatalf("valid old index hid changed blob: %+v, %v", got, err)
	}
	if !reflect.DeepEqual(before, snapshot(t, dir)) {
		t.Fatal("failed rebuild changed authoritative or cached state")
	}
}
