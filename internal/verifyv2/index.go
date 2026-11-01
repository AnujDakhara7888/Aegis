package verifyv2

import "aegis.local/runtime/internal/event"

const IndexSchemaVersion uint16 = 2

// Index is disposable state derived from a fully verified open v2 run. Its
// terminal hash is unauthenticated and must never substitute for a checkpoint.
// JSON serialization is deterministic with encoding/json; it is not signed.
type Index struct {
	SchemaVersion uint16       `json:"schema_version"`
	RunID         string       `json:"run_id"`
	EventCount    uint64       `json:"event_count"`
	TerminalHash  event.Digest `json:"terminal_event_hash"`
	Entries       []IndexEntry `json:"entries"`
}

// IndexEntry locates an entire framed record, including its length prefix and
// CRC32C, at a segment-local byte offset. Entries follow recorder sequence order.
type IndexEntry struct {
	Sequence      uint64       `json:"sequence"`
	EventID       string       `json:"event_id"`
	SegmentNumber uint32       `json:"segment_number"`
	Offset        int64        `json:"offset"`
	Length        int64        `json:"length"`
	EventHash     event.Digest `json:"event_hash"`
}

// BuildIndex verifies all segments and referenced blobs before deriving an index
// in memory. It never reads index.json or writes any file. The caller must keep
// the run tree quiescent under exclusive writer ownership, just as for Verify.
// Signed state is unsupported; any error returns the zero Index, without entries.
// A later consumer must verify authoritative state again before trusting cached
// locations: this index is neither a snapshot nor an authenticated terminal anchor.
func BuildIndex(runDir, runID string) (Index, error) {
	report, err := Verify(runDir, runID)
	if err != nil {
		return Index{}, err
	}
	index := Index{
		SchemaVersion: IndexSchemaVersion,
		RunID:         report.RunID,
		EventCount:    report.EventCount,
		TerminalHash:  report.TerminalHash,
		Entries:       make([]IndexEntry, 0),
	}
	for _, image := range report.Segments {
		for _, record := range image.Records {
			index.Entries = append(index.Entries, IndexEntry{
				Sequence:      record.Event.RecorderSequence,
				EventID:       record.Event.EventID,
				SegmentNumber: image.Header.SegmentNumber,
				Offset:        record.Offset,
				Length:        record.Length,
				EventHash:     record.EventHash,
			})
		}
	}
	return index, nil
}
