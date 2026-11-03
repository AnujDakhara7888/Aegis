package verifyv2

import (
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
	"aegis.local/runtime/internal/eventv2"
	"aegis.local/runtime/internal/segment"
)

type tailFixtureSegment struct {
	HeaderHex string `json:"header_hex"`
	Hex       string `json:"segment_hex"`
	Records   []struct {
		Event  eventv2.Event `json:"event"`
		Hash   event.Digest  `json:"event_hash"`
		Offset int64         `json:"offset"`
		Length int64         `json:"length"`
	} `json:"records"`
}

func tailFixture(t *testing.T, name string) []tailFixtureSegment {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../testdata/segment-v2", name))
	must(t, err)
	var fixture struct {
		Segments []tailFixtureSegment `json:"segments"`
	}
	must(t, json.Unmarshal(data, &fixture))
	return fixture.Segments
}

func tailFixtureBytes(t *testing.T, encoded string) []byte {
	t.Helper()
	data, err := hex.DecodeString(encoded)
	must(t, err)
	return data
}

// Expected counts, hashes, record locations and boundaries come from permanent
// independent fixtures. Every byte cut passes through actual filesystem reads.
func TestFilesystemTailPermanentFixtureCuts(t *testing.T) {
	for _, name := range []string{"01-empty-run.json", "02-linked-run.json"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, filepath.Join(dir, "blobs", "sha256", fmt.Sprintf("%x", sha256.Sum256(nil))), nil)
			var previousCount uint64
			var previousHash event.Digest
			var previousBlobs uint64
			for index, vector := range tailFixture(t, name) {
				path := filepath.Join(dir, fmt.Sprintf("events-%06d.aegislog", index+1))
				image := tailFixtureBytes(t, vector.Hex)
				headerEnd := len(tailFixtureBytes(t, vector.HeaderHex))
				for cut := 0; cut <= len(image); cut++ {
					put(t, path, image[:cut])
					before := snapshot(t, dir)
					got, err := InspectTail(dir, "run-1")
					if !reflect.DeepEqual(before, snapshot(t, dir)) {
						t.Fatalf("segment %d cut %d: inspection changed files", index+1, cut)
					}
					if cut < headerEnd {
						if !errors.Is(err, ErrTruncated) || !reflect.DeepEqual(got, TailInspection{}) {
							t.Fatalf("partial header accepted: %+v, %v", got, err)
						}
						continue
					}
					boundary, records := int64(headerEnd), 0
					count, hash, blobs := previousCount, previousHash, previousBlobs
					for _, record := range vector.Records {
						if record.Offset+record.Length <= int64(cut) {
							boundary, records = record.Offset+record.Length, records+1
							count, hash = count+1, record.Hash
							if record.Event.PayloadHash != nil {
								blobs = 1 // The fixture references only one empty blob.
							}
						}
					}
					if err != nil || got.FinalSegmentNumber != uint32(index+1) ||
						got.FinalSegmentBytes != boundary || got.IncompleteTailBytes != int64(cut)-boundary ||
						got.Report.RunID != "run-1" || got.Report.EventCount != count ||
						got.Report.TerminalHash != hash || got.Report.ReferencedBlobCount != blobs ||
						len(got.Report.Segments) != index+1 {
						t.Fatalf("segment %d cut %d: incorrect inspection: %+v, %v", index+1, cut, got, err)
					}
					last := got.Report.Segments[index]
					if len(last.Records) != records {
						t.Fatal("wrong retained record count")
					}
					for j, record := range last.Records {
						want := vector.Records[j]
						if !reflect.DeepEqual(record.Event, want.Event) || record.EventHash != want.Hash ||
							record.Offset != want.Offset || record.Length != want.Length {
							t.Fatal("retained event differs from independent fixture")
						}
					}
					if cut == len(image) {
						previousCount, previousHash, previousBlobs = count, hash, blobs
						strict, err := Verify(dir, "run-1")
						if err != nil || !reflect.DeepEqual(strict, got.Report) {
							t.Fatalf("complete inspection disagrees with strict verification: %v", err)
						}
					}
				}
			}
		})
	}
}

func requireTailFailureUnchanged(t *testing.T, dir, runID string, want error) {
	t.Helper()
	before := snapshot(t, dir)
	got, err := InspectTail(dir, runID)
	if !errors.Is(err, want) || !reflect.DeepEqual(got, TailInspection{}) {
		t.Fatalf("expected %v without partial inspection: %+v, %v", want, got, err)
	}
	if !reflect.DeepEqual(before, snapshot(t, dir)) {
		t.Fatal("failed inspection changed files")
	}
}

func TestFilesystemTailRequiresOnlyRetainedBlobReferences(t *testing.T) {
	vectors := tailFixture(t, "02-linked-run.json")
	dir := t.TempDir()
	put(t, filepath.Join(dir, "events-000001.aegislog"), tailFixtureBytes(t, vectors[0].Hex))
	path := filepath.Join(dir, "events-000002.aegislog")
	image := tailFixtureBytes(t, vectors[1].Hex)
	// Almost-complete bytes include a payload hash, but cannot establish an
	// authoritative reference. No blobs tree exists and the cache is forged.
	first := vectors[1].Records[0]
	put(t, path, image[:first.Offset+first.Length-1])
	put(t, filepath.Join(dir, "index.json"), []byte(`{"event_count":999}`))
	before := snapshot(t, dir)
	got, err := InspectTail(dir, "run-1")
	if err != nil || got.Report.EventCount != 1 || got.Report.ReferencedBlobCount != 0 ||
		got.FinalSegmentBytes != first.Offset || got.IncompleteTailBytes != first.Length-1 {
		t.Fatalf("incomplete bytes established a blob reference: %+v, %v", got, err)
	}
	if !reflect.DeepEqual(before, snapshot(t, dir)) {
		t.Fatal("inspection repaired the fragment or cache")
	}
	// Once that record is complete, its empty blob is mandatory, even with an
	// incomplete next record. A nonempty replacement must also fail closed.
	put(t, path, image[:first.Offset+first.Length+1])
	requireTailFailureUnchanged(t, dir, "run-1", ErrCorrupt)
	blob := filepath.Join(dir, "blobs", "sha256", first.Event.PayloadHash.String())
	put(t, blob, []byte("replacement"))
	requireTailFailureUnchanged(t, dir, "run-1", ErrCorrupt)
	put(t, blob, nil)
	before = snapshot(t, dir)
	got, err = InspectTail(dir, "run-1")
	if err != nil || got.Report.EventCount != 2 || got.Report.ReferencedBlobCount != 1 ||
		got.Report.TerminalHash != first.Hash || got.IncompleteTailBytes != 1 {
		t.Fatalf("valid retained prefix failed: %+v, %v", got, err)
	}
	if !reflect.DeepEqual(before, snapshot(t, dir)) {
		t.Fatal("inspection changed valid retained state")
	}
}

func TestFilesystemTailCannotHideEarlierFailures(t *testing.T) {
	for _, name := range []string{"retained blob", "retained CRC", "boundary", "nonterminal truncation", "manifest.json", "checkpoints"} {
		t.Run(name, func(t *testing.T) {
			dir, digest := linkedRun(t, []byte("payload"), nil)
			second := filepath.Join(dir, "events-000002.aegislog")
			image, err := os.ReadFile(second)
			must(t, err)
			if name == "boundary" {
				header, offset, err := segment.DecodeHeader(image)
				must(t, err)
				header.PreviousEventHash[0] ^= 1
				encoded, err := segment.EncodeHeader(header)
				must(t, err)
				image = append(encoded, image[offset:]...)
			}
			put(t, second, image[:len(image)-1])
			want := ErrCorrupt
			switch name {
			case "retained blob":
				put(t, filepath.Join(dir, "blobs", "sha256", digest.String()), []byte("PAYLOAD"))
			case "retained CRC", "nonterminal truncation":
				first := filepath.Join(dir, "events-000001.aegislog")
				data, err := os.ReadFile(first)
				must(t, err)
				if name == "retained CRC" {
					data[len(data)-1] ^= 1
				} else {
					data = data[:len(data)-1]
				}
				put(t, first, data)
			case "manifest.json", "checkpoints":
				must(t, os.Symlink("absent", filepath.Join(dir, name)))
				want = ErrUnsupportedState
			}
			requireTailFailureUnchanged(t, dir, "run-1", want)
		})
	}
}

func TestFilesystemTailMissingRunAndValidSuffixDeletion(t *testing.T) {
	dir, _ := linkedRun(t, nil, nil)
	before := snapshot(t, dir)
	got, err := InspectTail(filepath.Join(dir, "absent"), "run-1")
	if !errors.Is(err, ErrRunNotFound) || !reflect.DeepEqual(got, TailInspection{}) {
		t.Fatalf("missing run returned partial inspection or wrong error: %+v, %v", got, err)
	}
	if !reflect.DeepEqual(before, snapshot(t, dir)) {
		t.Fatal("missing-run inspection created files")
	}
	must(t, os.Remove(filepath.Join(dir, "events-000002.aegislog")))
	before = snapshot(t, dir)
	got, err = InspectTail(dir, "run-1")
	if err != nil || got.Report.EventCount != 1 || got.IncompleteTailBytes != 0 || got.FinalSegmentNumber != 1 {
		t.Fatalf("valid suffix deletion still requires an external anchor: %+v, %v", got, err)
	}
	if !reflect.DeepEqual(before, snapshot(t, dir)) {
		t.Fatal("inspection changed remaining prefix")
	}
}
