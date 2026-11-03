// Package verifyv2 checks filesystem images of open segmented runs. It never
// writes, recovers, signs, or treats an index as authoritative.
package verifyv2

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/segment"
)

var (
	ErrCorrupt          = segment.ErrCorrupt
	ErrTruncated        = segment.ErrTruncated
	ErrRunNotFound      = errors.New("v2 run directory not found")
	ErrUnsupportedState = errors.New("v2 signed state verification is not implemented")
)

// Report is reconstructed from verified segments and referenced blobs alone.
// A successful report is not an authenticated checkpoint or durability receipt.
type Report struct {
	RunID               string
	Segments            []segment.VerifiedSegment
	EventCount          uint64
	TerminalHash        event.Digest
	ReferencedBlobCount uint64
}

// Verify checks a caller-selected run directory against an expected run ID.
// The caller must keep this tree quiescent under exclusive writer ownership;
// this is not a filesystem snapshot or protection against concurrent host attacks.
// runDir is trusted configuration. Beneath it, symlinked segments and referenced
// blob path components are rejected; os.Root confines filesystem access to the tree.
// Signed state is refused until expected-key v2 verification is implemented.
// Errors return no partial report, and incomplete final data is never repaired.
func Verify(runDir, runID string) (Report, error) {
	root, err := openRun(runDir, runID)
	if err != nil {
		return Report{}, err
	}
	defer root.Close()
	images, err := readImages(root)
	if err != nil {
		return Report{}, err
	}
	verified, err := segment.VerifyRun(runID, images)
	if err != nil {
		return Report{}, err
	}
	return verifyReport(root, runID, verified)
}

func openRun(runDir, runID string) (*os.Root, error) {
	if err := event.ValidateID(runID); err != nil {
		return nil, fmt.Errorf("%w: invalid expected run ID", ErrCorrupt)
	}
	root, err := os.OpenRoot(runDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("open run directory: %w", err)
	}
	return root, nil
}

func readImages(root *os.Root) ([][]byte, error) {
	entries, err := readDirectory(root)
	if err != nil {
		return nil, err
	}
	// Inspect every entry before reading segments, so signed state never silently
	// falls back to unauthenticated open-run verification, even if it is malformed.
	for _, entry := range entries {
		if entry.Name() == "manifest.json" || entry.Name() == "checkpoints" {
			return nil, fmt.Errorf("%w: %s is present", ErrUnsupportedState, entry.Name())
		}
	}
	type segmentFile struct {
		name   string
		number uint32
	}
	var files []segmentFile
	for _, entry := range entries {
		name := entry.Name()
		if name == "blobs" || name == "index.json" {
			continue // Only referenced blobs are read; the index is never opened.
		}
		number, err := segmentNumber(name)
		if err != nil {
			return nil, err
		}
		files = append(files, segmentFile{name, number})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].number < files[j].number })
	images := make([][]byte, 0, len(files))
	for index, file := range files {
		if uint64(file.number) != uint64(index)+1 {
			return nil, fmt.Errorf("%w: missing segment %d", ErrCorrupt, index+1)
		}
		image, err := readSegment(root, file.name)
		if err != nil {
			return nil, err
		}
		images = append(images, image)
	}
	return images, nil
}

func verifyReport(root *os.Root, runID string, verified []segment.VerifiedSegment) (Report, error) {
	report := Report{RunID: runID, Segments: verified}
	references := make(map[event.Digest]uint64)
	for _, image := range verified {
		for _, record := range image.Records {
			report.EventCount++
			report.TerminalHash = record.EventHash
			if digest := record.Event.PayloadHash; digest != nil {
				size := record.Event.PayloadSize
				if previousSize, exists := references[*digest]; exists && previousSize != size {
					return Report{}, fmt.Errorf("%w: conflicting sizes for blob %s", ErrCorrupt, digest)
				}
				references[*digest] = size
			}
		}
	}
	if len(references) != 0 {
		if err := verifyBlobs(root, references); err != nil {
			return Report{}, err
		}
	}
	report.ReferencedBlobCount = uint64(len(references))
	return report, nil
}

func segmentNumber(name string) (uint32, error) {
	const prefix, suffix = "events-", ".aegislog"
	if strings.HasPrefix(name, prefix) && strings.HasSuffix(name, suffix) {
		digits := strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix)
		number, err := strconv.ParseUint(digits, 10, 32)
		if err == nil && number > 0 && name == fmt.Sprintf("events-%06d.aegislog", number) {
			return uint32(number), nil
		}
	}
	return 0, fmt.Errorf("%w: unrecognized or noncanonical run entry %q", ErrCorrupt, name)
}

func readDirectory(root *os.Root) ([]os.DirEntry, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, fmt.Errorf("open directory: %w", err)
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}
	return entries, nil
}

func openDirectory(parent *os.Root, name string) (*os.Root, error) {
	info, err := parent.Lstat(name)
	if err != nil {
		return nil, fmt.Errorf("%w: inspect directory %s: %w", ErrCorrupt, name, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%w: %s must be a directory without a symlink", ErrCorrupt, name)
	}
	root, err := parent.OpenRoot(name)
	if err != nil {
		return nil, fmt.Errorf("%w: open directory %s: %w", ErrCorrupt, name, err)
	}
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		root.Close()
		return nil, fmt.Errorf("%w: directory %s changed during open", ErrCorrupt, name)
	}
	return root, nil
}

func openRegular(root *os.Root, name string, maxBytes int64) (*os.File, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, fmt.Errorf("%w: inspect %s: %w", ErrCorrupt, name, err)
	}
	if !info.Mode().IsRegular() || info.Size() < 0 || info.Size() > maxBytes {
		return nil, fmt.Errorf("%w: %s has invalid type or size", ErrCorrupt, name)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, fmt.Errorf("%w: open %s: %w", ErrCorrupt, name, err)
	}
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) || opened.Size() != info.Size() {
		f.Close()
		return nil, fmt.Errorf("%w: %s changed during open", ErrCorrupt, name)
	}
	return f, nil
}

func readSegment(root *os.Root, name string) ([]byte, error) {
	f, err := openRegular(root, name, segment.MaxSegmentBytes)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, segment.MaxSegmentBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read segment %s: %w", name, err)
	}
	if len(data) > segment.MaxSegmentBytes {
		return nil, fmt.Errorf("%w: segment %s exceeds byte limit", ErrCorrupt, name)
	}
	return data, nil
}

func verifyBlobs(root *os.Root, references map[event.Digest]uint64) error {
	blobs, err := openDirectory(root, "blobs")
	if err != nil {
		return err
	}
	defer blobs.Close()
	shaDir, err := openDirectory(blobs, "sha256")
	if err != nil {
		return err
	}
	defer shaDir.Close()
	for digest, size := range references {
		if err := verifyBlob(shaDir, digest, size); err != nil {
			return err
		}
	}
	return nil
}

func verifyBlob(root *os.Root, digest event.Digest, size uint64) error {
	f, err := openRegular(root, digest.String(), int64(size))
	if err != nil {
		return err
	}
	defer f.Close()
	hash := sha256.New()
	// Size is already validated by eventv2. Bound reads even if the file grows.
	count, err := io.Copy(hash, io.LimitReader(f, int64(size)+1))
	if err != nil {
		return fmt.Errorf("read blob %s: %w", digest, err)
	}
	if uint64(count) != size || event.Digest(hash.Sum(nil)) != digest {
		return fmt.Errorf("%w: blob %s size or SHA-256 mismatch", ErrCorrupt, digest)
	}
	return nil
}
