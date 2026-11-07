package segment

import (
	"errors"
	"fmt"

	"aegis.local/runtime/internal/event"
)

// VerifiedSegment retains segment-local offsets for a future disposable index.
type VerifiedSegment struct {
	Header  Header
	Records []Record
}

// VerifyRun checks ordered images of a complete v2 open run without changing
// them. An empty run has one header-only segment, not an empty image list.
// It verifies structure and lineage, not blobs, signatures, or source identity.
// A valid terminal suffix can be removed undetectably without an external anchor.
// No partial result is returned on error, including a truncated final segment.
func VerifyRun(runID string, images [][]byte) ([]VerifiedSegment, error) {
	if event.ValidateID(runID) != nil || len(images) == 0 {
		return nil, fmt.Errorf("%w: invalid run ID or missing initial segment", ErrCorrupt)
	}
	type sourceIdentity struct {
		source   event.Source
		instance string
	}
	seenIDs := make(map[string]struct{})
	sources := make(map[sourceIdentity]uint64)
	var previous event.Digest
	var sequence uint64
	verified := make([]VerifiedSegment, 0, len(images))
	for index, data := range images {
		header, records, err := Verify(data)
		if err != nil {
			if index < len(images)-1 && errors.Is(err, ErrTruncated) {
				return nil, fmt.Errorf("%w: nonterminal segment %d is incomplete", ErrCorrupt, index+1)
			}
			if errors.Is(err, ErrTruncated) {
				// A partial suffix must not hide a complete invalid parent, ID or
				// source sequence in this segment. Inspection rechecks the complete
				// retained prefix; its VerifyRun call has no incomplete record, so
				// this does not recurse on the same truncated image.
				if _, prefixErr := InspectTail(runID, images); errors.Is(prefixErr, ErrCorrupt) {
					return nil, prefixErr
				}
			}
			return nil, fmt.Errorf("segment %d: %w", index+1, err)
		}
		if uint64(header.SegmentNumber) != uint64(index)+1 || header.RunID != runID {
			return nil, fmt.Errorf("%w: segment number or run binding mismatch", ErrCorrupt)
		}
		if sequence == ^uint64(0) || header.FirstRecorderSequence != sequence+1 || header.PreviousEventHash != previous {
			return nil, fmt.Errorf("%w: segment boundary sequence or predecessor mismatch", ErrCorrupt)
		}
		if len(records) == 0 && index < len(images)-1 {
			return nil, fmt.Errorf("%w: empty nonterminal segment", ErrCorrupt)
		}
		for _, record := range records {
			logical := record.Event
			if _, exists := seenIDs[logical.EventID]; exists {
				return nil, fmt.Errorf("%w: duplicate event ID across segments", ErrCorrupt)
			}
			if logical.ParentEventID != nil {
				if _, exists := seenIDs[*logical.ParentEventID]; !exists {
					return nil, fmt.Errorf("%w: parent is not an earlier event in this run", ErrCorrupt)
				}
			}
			source := sourceIdentity{logical.Source, logical.SourceInstanceID}
			last := sources[source]
			if last == ^uint64(0) || logical.SourceSequence != last+1 {
				return nil, fmt.Errorf("%w: run source sequence mismatch", ErrCorrupt)
			}
			sources[source] = logical.SourceSequence
			seenIDs[logical.EventID] = struct{}{}
			sequence = logical.RecorderSequence
			previous = record.EventHash
		}
		verified = append(verified, VerifiedSegment{Header: header, Records: records})
	}
	return verified, nil
}
