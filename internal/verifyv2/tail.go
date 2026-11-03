package verifyv2

import "aegis.local/runtime/internal/segment"

// TailInspection reports a verified retained prefix and a segment-local boundary.
// Report contains only complete records and their verified referenced blobs.
// IncompleteTailBytes is zero for a complete run. This is not a durability receipt
// or authorization to truncate: no files are changed or synchronized.
type TailInspection struct {
	Report              Report
	FinalSegmentNumber  uint32
	FinalSegmentBytes   int64
	IncompleteTailBytes int64
}

// InspectTail reads the same quiescent, exclusively owned directory as Verify,
// but permits an incomplete final record after a complete final segment header.
// All retained records and referenced blobs must verify before any result is
// returned. Partial headers, nonterminal truncation and complete corruption fail
// closed. Any signed-state marker is refused, even beside an incomplete record.
// The index and blobs referenced only by incomplete bytes are never trusted.
// Errors return the zero inspection. This cannot detect valid suffix deletion,
// prove a crash occurred, authenticate checkpoint bounds, or perform recovery.
func InspectTail(runDir, runID string) (TailInspection, error) {
	root, err := openRun(runDir, runID)
	if err != nil {
		return TailInspection{}, err
	}
	defer root.Close()
	images, err := readImages(root)
	if err != nil {
		return TailInspection{}, err
	}
	tail, err := segment.InspectTail(runID, images)
	if err != nil {
		return TailInspection{}, err
	}
	report, err := verifyReport(root, runID, tail.Segments)
	if err != nil {
		return TailInspection{}, err
	}
	return TailInspection{
		Report: report, FinalSegmentNumber: tail.Segments[len(tail.Segments)-1].Header.SegmentNumber,
		FinalSegmentBytes: tail.FinalSegmentBytes, IncompleteTailBytes: tail.IncompleteTailBytes,
	}, nil
}
