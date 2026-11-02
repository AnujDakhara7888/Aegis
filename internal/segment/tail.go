package segment

import (
	"errors"
	"fmt"
)

// TailInspection describes supplied open-run images without changing them.
// Segments contains only complete verified records. FinalSegmentBytes is the
// retained byte boundary in the last image; IncompleteTailBytes is the remaining
// incomplete record fragment (zero for a complete run).
type TailInspection struct {
	Segments            []VerifiedSegment
	FinalSegmentBytes   int64
	IncompleteTailBytes int64
}

// InspectTail verifies a complete run or the prefix before an incomplete final
// record in its last segment. A complete final header is required. Nonterminal
// truncation and complete invalid records fail closed, with no partial result.
//
// This is byte-image inspection, not recovery authorization: it does not check
// blobs, signed checkpoints, filesystem state or durability. Callers must enforce
// those constraints before any future repair. Inputs must remain quiescent during
// the call. No bytes are changed, and valid suffix deletion is not detectable.
func InspectTail(runID string, images [][]byte) (TailInspection, error) {
	if len(images) == 0 {
		return TailInspection{}, fmt.Errorf("%w: missing initial segment", ErrCorrupt)
	}
	last := images[len(images)-1]
	if len(last) > MaxSegmentBytes {
		return TailInspection{}, fmt.Errorf("%w: final segment exceeds byte limit", ErrCorrupt)
	}
	_, offset, err := DecodeHeader(last)
	if err != nil {
		return TailInspection{}, fmt.Errorf("final segment header: %w", err)
	}
	for count := 0; offset < len(last); count++ {
		if count >= MaxSegmentRecords {
			return TailInspection{}, fmt.Errorf("%w: too many final segment records", ErrCorrupt)
		}
		_, length, err := DecodeRecord(last[offset:])
		if errors.Is(err, ErrTruncated) {
			break
		}
		if err != nil {
			return TailInspection{}, fmt.Errorf("final record at byte %d: %w", offset, err)
		}
		offset += length
	}
	// Copy the outer slice so shortening the candidate cannot change the caller's
	// slice headers. VerifyRun checks all retained cross-segment semantics.
	prefix := append([][]byte(nil), images...)
	prefix[len(prefix)-1] = last[:offset]
	verified, err := VerifyRun(runID, prefix)
	if err != nil {
		return TailInspection{}, err
	}
	return TailInspection{
		Segments: verified, FinalSegmentBytes: int64(offset),
		IncompleteTailBytes: int64(len(last) - offset),
	}, nil
}
