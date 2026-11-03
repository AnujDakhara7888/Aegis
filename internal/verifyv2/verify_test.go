package verifyv2

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/eventv2"
	"aegis.local/runtime/internal/segment"
)

func put(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func linkedRun(t *testing.T, payload []byte, secondSize *uint64) (string, event.Digest) {
	t.Helper()
	dir := t.TempDir()
	digest := event.Digest(sha256.Sum256(payload))
	var previous event.Digest
	for index := 1; index <= 2; index++ {
		logical := eventv2.Event{
			EncodingVersion: 2, SchemaVersion: 2, RunID: "run-1", EventID: fmt.Sprintf("event-%d", index),
			Source: event.SourceRecorder, SourceInstanceID: "recorder-1", SourceSequence: uint64(index),
			RecorderSequence: uint64(index), Kind: event.KindRunStarted, Phase: event.PhaseInstant,
			PolicyDecision: event.PolicyDecisionNone, SideEffectClass: event.SideEffectClassNone,
			ReplayBehavior: event.ReplayBehaviorUnspecified, PreviousEventHash: previous,
			PayloadHash: &digest, PayloadSize: uint64(len(payload)),
		}
		if index == 2 && secondSize != nil {
			logical.PayloadSize = *secondSize
		}
		header, err := segment.EncodeHeader(segment.Header{RunID: "run-1", SegmentNumber: uint32(index),
			FirstRecorderSequence: uint64(index), PreviousEventHash: previous})
		if err != nil {
			t.Fatal(err)
		}
		record, err := segment.EncodeRecord(logical)
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(dir, fmt.Sprintf("events-%06d.aegislog", index)), append(header, record...))
		previous, err = eventv2.Hash(logical)
		if err != nil {
			t.Fatal(err)
		}
	}
	put(t, filepath.Join(dir, "blobs", "sha256", digest.String()), payload)
	return dir, digest
}

// Content, entry names, modes and symlink targets must remain identical. Access
// times are deliberately excluded: ordinary reads may update them on some hosts.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	result := make(map[string]string)
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		value := info.Mode().String()
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			value += fmt.Sprintf(":%x", sha256.Sum256(data))
		} else if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			value += ":" + target
		}
		result[path] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func requireFailureUnchanged(t *testing.T, dir, runID string, want error) {
	t.Helper()
	before := snapshot(t, dir)
	report, err := Verify(dir, runID)
	if !errors.Is(err, want) || !reflect.DeepEqual(report, Report{}) {
		t.Fatalf("expected %v and no partial report; got %+v, %v", want, report, err)
	}
	index, err := BuildIndex(dir, runID)
	if !errors.Is(err, want) || !reflect.DeepEqual(index, Index{}) {
		t.Fatalf("expected %v and no partial index; got %+v, %v", want, index, err)
	}
	// Final record truncation is intentionally inspectable; the filesystem tail
	// tests check its retained report separately. All other shared failures must
	// also fail inspection, including signed markers, symlinks and special files.
	if !errors.Is(want, ErrTruncated) {
		tail, err := InspectTail(dir, runID)
		if !errors.Is(err, want) || !reflect.DeepEqual(tail, TailInspection{}) {
			t.Fatalf("expected %v and no partial inspection; got %+v, %v", want, tail, err)
		}
	}
	if !reflect.DeepEqual(snapshot(t, dir), before) {
		t.Fatal("failed verification changed filesystem state")
	}
}

func TestFilesystemRunAndSharedBlob(t *testing.T) {
	for _, payload := range [][]byte{nil, []byte("payload\x00\xff")} {
		t.Run(fmt.Sprintf("size-%d", len(payload)), func(t *testing.T) {
			dir, _ := linkedRun(t, payload, nil)
			// The derived index and unreferenced blobs must never be authority.
			put(t, filepath.Join(dir, "index.json"), []byte("invalid index"))
			put(t, filepath.Join(dir, "blobs", "sha256", "orphan"), []byte("invalid orphan"))
			before := snapshot(t, dir)
			report, err := Verify(dir, "run-1")
			if err != nil || report.RunID != "run-1" || report.EventCount != 2 ||
				len(report.Segments) != 2 || report.ReferencedBlobCount != 1 ||
				report.TerminalHash != report.Segments[1].Records[0].EventHash {
				t.Fatalf("incorrect verified report: %+v, %v", report, err)
			}
			if !reflect.DeepEqual(snapshot(t, dir), before) {
				t.Fatal("successful verification changed filesystem state")
			}
		})
	}
}

func TestPermanentRunFixturesOnDisk(t *testing.T) {
	for _, name := range []string{"01-empty-run.json", "02-linked-run.json"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("../../testdata/segment-v2", name))
			if err != nil {
				t.Fatal(err)
			}
			var fixture struct {
				Segments []struct {
					SegmentHex string `json:"segment_hex"`
				} `json:"segments"`
			}
			if err := json.Unmarshal(data, &fixture); err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			for index, image := range fixture.Segments {
				data, err := hex.DecodeString(image.SegmentHex)
				if err != nil {
					t.Fatal(err)
				}
				put(t, filepath.Join(dir, fmt.Sprintf("events-%06d.aegislog", index+1)), data)
			}
			// Only the linked fixture references the SHA-256 of a present empty blob.
			if name == "02-linked-run.json" {
				put(t, filepath.Join(dir, "blobs", "sha256", fmt.Sprintf("%x", sha256.Sum256(nil))), nil)
			}
			report, err := Verify(dir, "run-1")
			if err != nil || len(report.Segments) != len(fixture.Segments) {
				t.Fatalf("permanent fixture failed: %v", err)
			}
			if name == "01-empty-run.json" && (report.EventCount != 0 || report.TerminalHash != (event.Digest{}) || report.ReferencedBlobCount != 0) {
				t.Fatalf("invalid empty run report: %+v", report)
			}
		})
	}
}

func TestSegmentNameBoundaries(t *testing.T) {
	for _, number := range []uint32{1, 999999, 1000000, ^uint32(0)} {
		name := fmt.Sprintf("events-%06d.aegislog", number)
		got, err := segmentNumber(name)
		if err != nil || got != number {
			t.Fatalf("valid filename %q rejected: %v", name, err)
		}
	}
	for _, name := range []string{"events-1.aegislog", "events-000000.aegislog", "events-0000001.aegislog",
		"events-+00001.aegislog", "events-4294967296.aegislog", "events--00001.aegislog",
		"events-000001.aegislog.bak", "events-000001.AEGISLOG", "events.jsonl", ".append-temp"} {
		if _, err := segmentNumber(name); !errors.Is(err, ErrCorrupt) {
			t.Fatalf("ambiguous name accepted: %q, %v", name, err)
		}
	}
}

func TestDiscoveryFailsClosed(t *testing.T) {
	tests := []struct {
		name   string
		change func(string)
	}{
		{"missing first", func(dir string) { must(t, os.Remove(filepath.Join(dir, "events-000001.aegislog"))) }},
		{"missing middle", func(dir string) {
			must(t, os.Rename(filepath.Join(dir, "events-000002.aegislog"), filepath.Join(dir, "events-000003.aegislog")))
		}},
		{"alias", func(dir string) {
			must(t, os.Rename(filepath.Join(dir, "events-000001.aegislog"), filepath.Join(dir, "events-1.aegislog")))
		}},
		{"mixed v1", func(dir string) { put(t, filepath.Join(dir, "events.jsonl"), nil) }},
		{"segment directory", func(dir string) {
			path := filepath.Join(dir, "events-000001.aegislog")
			must(t, os.Remove(path))
			must(t, os.Mkdir(path, 0o700))
		}},
		{"oversized segment", func(dir string) {
			must(t, os.Truncate(filepath.Join(dir, "events-000001.aegislog"), segment.MaxSegmentBytes+1))
		}},
		{"header filename mismatch", func(dir string) {
			first := filepath.Join(dir, "events-000001.aegislog")
			second := filepath.Join(dir, "events-000002.aegislog")
			must(t, os.Rename(first, filepath.Join(dir, "temporary")))
			must(t, os.Rename(second, first))
			must(t, os.Rename(filepath.Join(dir, "temporary"), second))
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir, _ := linkedRun(t, []byte("payload"), nil)
			test.change(dir)
			requireFailureUnchanged(t, dir, "run-1", ErrCorrupt)
		})
	}
	dir := t.TempDir()
	requireFailureUnchanged(t, dir, "run-1", ErrCorrupt)
	requireFailureUnchanged(t, dir, "../run", ErrCorrupt)
	if _, err := Verify(filepath.Join(dir, "missing"), "run-1"); !errors.Is(err, ErrRunNotFound) {
		t.Fatalf("missing run not identified: %v", err)
	}
	index, err := BuildIndex(filepath.Join(dir, "missing"), "run-1")
	if !errors.Is(err, ErrRunNotFound) || !reflect.DeepEqual(index, Index{}) {
		t.Fatalf("missing run returned a partial index or wrong error: %+v, %v", index, err)
	}
	populated, _ := linkedRun(t, nil, nil)
	requireFailureUnchanged(t, populated, "run-2", ErrCorrupt)
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestIncompleteAndCorruptSegmentsAreNeverRepaired(t *testing.T) {
	for _, terminal := range []bool{false, true} {
		for _, incomplete := range []bool{false, true} {
			dir, _ := linkedRun(t, nil, nil)
			index := 1
			if terminal {
				index = 2
			}
			path := filepath.Join(dir, fmt.Sprintf("events-%06d.aegislog", index))
			data, err := os.ReadFile(path)
			must(t, err)
			want := ErrCorrupt
			if incomplete {
				data = data[:len(data)-1]
				if terminal {
					want = ErrTruncated
				}
			} else {
				data[len(data)-1] ^= 1
			}
			put(t, path, data)
			requireFailureUnchanged(t, dir, "run-1", want)
		}
	}
}

func TestBlobFailures(t *testing.T) {
	tests := []struct {
		name   string
		change func(string, string)
	}{
		{"missing blob", func(_, path string) { must(t, os.Remove(path)) }},
		{"replaced same size", func(_, path string) { put(t, path, []byte("PAYLOAD")) }},
		{"short blob", func(_, path string) { put(t, path, []byte("short")) }},
		{"long blob", func(_, path string) { put(t, path, []byte("long payload")) }},
		{"blob directory", func(_, path string) {
			must(t, os.Remove(path))
			must(t, os.Mkdir(path, 0o700))
		}},
		{"missing blob tree", func(dir, _ string) { must(t, os.RemoveAll(filepath.Join(dir, "blobs"))) }},
		{"missing digest directory", func(dir, _ string) { must(t, os.RemoveAll(filepath.Join(dir, "blobs", "sha256"))) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir, digest := linkedRun(t, []byte("payload"), nil)
			test.change(dir, filepath.Join(dir, "blobs", "sha256", digest.String()))
			requireFailureUnchanged(t, dir, "run-1", ErrCorrupt)
		})
	}
	wrongSize := uint64(8)
	dir, _ := linkedRun(t, []byte("payload"), &wrongSize)
	requireFailureUnchanged(t, dir, "run-1", ErrCorrupt)
}

func TestSymlinksAreRejectedBelowConfiguredRoot(t *testing.T) {
	for _, relative := range []string{"events-000001.aegislog", "blobs", "blobs/sha256", "blob"} {
		for _, external := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/external-%v", relative, external), func(t *testing.T) {
				dir, digest := linkedRun(t, []byte("payload"), nil)
				name := relative
				if name == "blob" {
					name = "blobs/sha256/" + digest.String()
				}
				path := filepath.Join(dir, name)
				// Move the real object aside and make its old path a symlink. The
				// internal target remains within runDir; both variants must fail.
				target := filepath.Join(filepath.Dir(path), "saved")
				if name == "events-000001.aegislog" || name == "blobs" {
					// A top-level unknown name would fail discovery before testing
					// symlink safety. The ignored index may contain any bytes/type.
					target = filepath.Join(dir, "index.json")
				}
				if external {
					target = filepath.Join(t.TempDir(), "saved")
				}
				must(t, os.Rename(path, target))
				link := target
				if !external {
					link, err := filepath.Rel(filepath.Dir(path), target)
					must(t, err)
					must(t, os.Symlink(link, path))
				} else {
					must(t, os.Symlink(link, path))
				}
				requireFailureUnchanged(t, dir, "run-1", ErrCorrupt)
			})
		}
	}
}

func TestSignedStateCannotFallBackToOpenVerification(t *testing.T) {
	for _, marker := range []string{"manifest.json", "checkpoints"} {
		for _, kind := range []string{"file", "directory", "dangling symlink"} {
			t.Run(marker+"/"+kind, func(t *testing.T) {
				dir, _ := linkedRun(t, nil, nil)
				path := filepath.Join(dir, marker)
				switch kind {
				case "file":
					put(t, path, []byte("malformed signed state"))
				case "directory":
					must(t, os.Mkdir(path, 0o700))
				case "dangling symlink":
					must(t, os.Symlink("missing", path))
				}
				requireFailureUnchanged(t, dir, "run-1", ErrUnsupportedState)
			})
		}
	}
}

func TestValidSuffixDeletionStillNeedsAnExternalAnchor(t *testing.T) {
	dir, _ := linkedRun(t, nil, nil)
	must(t, os.Remove(filepath.Join(dir, "events-000002.aegislog")))
	report, err := Verify(dir, "run-1")
	if err != nil || report.EventCount != 1 {
		t.Fatalf("valid prefix should pass unauthenticated verification: %+v, %v", report, err)
	}
}
