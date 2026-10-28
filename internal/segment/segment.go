// Package segment defines and verifies the version-two append-only segment frame.
package segment

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"unicode/utf8"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/eventv2"
)

const (
	Magic             = "AEGIS-SEGMENT-V2"
	FormatVersion     = uint16(2)
	MaxHeaderBytes    = 512
	MaxRecordBody     = eventv2.MaxCanonicalBytes + 32
	MaxSegmentBytes   = 16 << 20
	MaxSegmentRecords = 10_000
)

var (
	ErrTruncated = errors.New("truncated segment data")
	ErrCorrupt   = errors.New("corrupt segment data")
	crcTable     = crc32.MakeTable(crc32.Castagnoli)
)

type Header struct {
	RunID                 string
	SegmentNumber         uint32
	FirstRecorderSequence uint64
	PreviousEventHash     event.Digest
	CreatedAtUnixNano     int64
}

type Record struct {
	Event     eventv2.Event
	EventHash event.Digest
	Offset    int64
	Length    int64
}

func EncodeHeader(header Header) ([]byte, error) {
	if event.ValidateID(header.RunID) != nil {
		return nil, fmt.Errorf("invalid run ID")
	}
	if header.SegmentNumber == 0 || header.FirstRecorderSequence == 0 {
		return nil, fmt.Errorf("segment number and first recorder sequence must be positive")
	}
	encoded := make([]byte, 0, 96)
	encoded = append(encoded, Magic...)
	encoded = binary.BigEndian.AppendUint16(encoded, FormatVersion)
	encoded = binary.BigEndian.AppendUint32(encoded, uint32(len(header.RunID)))
	encoded = append(encoded, header.RunID...)
	encoded = binary.BigEndian.AppendUint32(encoded, header.SegmentNumber)
	encoded = binary.BigEndian.AppendUint64(encoded, header.FirstRecorderSequence)
	encoded = append(encoded, header.PreviousEventHash[:]...)
	encoded = binary.BigEndian.AppendUint64(encoded, uint64(header.CreatedAtUnixNano))
	encoded = binary.BigEndian.AppendUint32(encoded, crc32.Checksum(encoded, crcTable))
	if len(encoded) > MaxHeaderBytes {
		return nil, fmt.Errorf("segment header exceeds %d bytes", MaxHeaderBytes)
	}
	return encoded, nil
}

func DecodeHeader(data []byte) (Header, int, error) {
	minimum := len(Magic) + 2 + 4
	if len(data) < minimum {
		return Header{}, 0, ErrTruncated
	}
	if string(data[:len(Magic)]) != Magic {
		return Header{}, 0, fmt.Errorf("%w: invalid header magic", ErrCorrupt)
	}
	offset := len(Magic)
	version := binary.BigEndian.Uint16(data[offset : offset+2])
	offset += 2
	if version != FormatVersion {
		return Header{}, 0, fmt.Errorf("%w: unsupported segment version %d", ErrCorrupt, version)
	}
	runLength := binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4
	if runLength == 0 || runLength > event.MaxIDBytes {
		return Header{}, 0, fmt.Errorf("%w: invalid run ID length", ErrCorrupt)
	}
	total := offset + int(runLength) + 4 + 8 + 32 + 8 + 4
	if total > MaxHeaderBytes {
		return Header{}, 0, fmt.Errorf("%w: oversized segment header", ErrCorrupt)
	}
	if len(data) < total {
		return Header{}, 0, ErrTruncated
	}
	runBytes := data[offset : offset+int(runLength)]
	offset += int(runLength)
	if !utf8.Valid(runBytes) || event.ValidateID(string(runBytes)) != nil {
		return Header{}, 0, fmt.Errorf("%w: invalid run ID", ErrCorrupt)
	}
	header := Header{RunID: string(runBytes)}
	header.SegmentNumber = binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4
	header.FirstRecorderSequence = binary.BigEndian.Uint64(data[offset : offset+8])
	offset += 8
	copy(header.PreviousEventHash[:], data[offset:offset+32])
	offset += 32
	header.CreatedAtUnixNano = int64(binary.BigEndian.Uint64(data[offset : offset+8]))
	offset += 8
	wantChecksum := binary.BigEndian.Uint32(data[offset : offset+4])
	if header.SegmentNumber == 0 || header.FirstRecorderSequence == 0 {
		return Header{}, 0, fmt.Errorf("%w: invalid header counters", ErrCorrupt)
	}
	if got := crc32.Checksum(data[:offset], crcTable); got != wantChecksum {
		return Header{}, 0, fmt.Errorf("%w: header checksum mismatch", ErrCorrupt)
	}
	return header, total, nil
}

func EncodeRecord(logical eventv2.Event) ([]byte, error) {
	canonical, err := eventv2.Canonical(logical)
	if err != nil {
		return nil, err
	}
	hash, err := eventv2.Hash(logical)
	if err != nil {
		return nil, err
	}
	bodyLength := len(canonical) + len(hash)
	if bodyLength > MaxRecordBody {
		return nil, fmt.Errorf("record body exceeds %d bytes", MaxRecordBody)
	}
	encoded := make([]byte, 0, 4+bodyLength+4)
	encoded = binary.BigEndian.AppendUint32(encoded, uint32(bodyLength))
	encoded = append(encoded, canonical...)
	encoded = append(encoded, hash[:]...)
	encoded = binary.BigEndian.AppendUint32(encoded, crc32.Checksum(encoded, crcTable))
	return encoded, nil
}

func DecodeRecord(data []byte) (Record, int, error) {
	if len(data) < 4 {
		return Record{}, 0, ErrTruncated
	}
	bodyLength := binary.BigEndian.Uint32(data[:4])
	if bodyLength < 32 || bodyLength > MaxRecordBody {
		return Record{}, 0, fmt.Errorf("%w: invalid record body length %d", ErrCorrupt, bodyLength)
	}
	total := 4 + int(bodyLength) + 4
	if len(data) < total {
		return Record{}, 0, ErrTruncated
	}
	body := data[4 : 4+bodyLength]
	wantChecksum := binary.BigEndian.Uint32(data[4+bodyLength : total])
	if got := crc32.Checksum(data[:4+bodyLength], crcTable); got != wantChecksum {
		return Record{}, 0, fmt.Errorf("%w: record checksum mismatch", ErrCorrupt)
	}
	canonical := body[:len(body)-32]
	logical, err := eventv2.DecodeCanonical(canonical)
	if err != nil {
		return Record{}, 0, fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	var storedHash event.Digest
	copy(storedHash[:], body[len(body)-32:])
	wantHash, err := eventv2.Hash(logical)
	if err != nil || !bytes.Equal(storedHash[:], wantHash[:]) {
		return Record{}, 0, fmt.Errorf("%w: event hash mismatch", ErrCorrupt)
	}
	return Record{Event: logical, EventHash: storedHash, Length: int64(total)}, total, nil
}

// Verify validates one complete segment image and its internal chain.
func Verify(data []byte) (Header, []Record, error) {
	if len(data) > MaxSegmentBytes {
		return Header{}, nil, fmt.Errorf("%w: segment exceeds %d bytes", ErrCorrupt, MaxSegmentBytes)
	}
	header, offset, err := DecodeHeader(data)
	if err != nil {
		return Header{}, nil, err
	}
	records := make([]Record, 0)
	previous := header.PreviousEventHash
	wantSequence := header.FirstRecorderSequence
	seenEventIDs := make(map[string]struct{})
	sourceSequences := make(map[string]uint64)
	for offset < len(data) {
		if len(records) >= MaxSegmentRecords {
			return Header{}, nil, fmt.Errorf("%w: too many segment records", ErrCorrupt)
		}
		record, length, err := DecodeRecord(data[offset:])
		if err != nil {
			return Header{}, nil, fmt.Errorf("record at byte %d: %w", offset, err)
		}
		if record.Event.RunID != header.RunID {
			return Header{}, nil, fmt.Errorf("%w: record run ID mismatch", ErrCorrupt)
		}
		if record.Event.RecorderSequence != wantSequence {
			return Header{}, nil, fmt.Errorf("%w: recorder sequence mismatch", ErrCorrupt)
		}
		if record.Event.PreviousEventHash != previous {
			return Header{}, nil, fmt.Errorf("%w: predecessor hash mismatch", ErrCorrupt)
		}
		if _, exists := seenEventIDs[record.Event.EventID]; exists {
			return Header{}, nil, fmt.Errorf("%w: duplicate event ID", ErrCorrupt)
		}
		sourceKey := fmt.Sprintf("%d\x00%s", record.Event.Source, record.Event.SourceInstanceID)
		if last, exists := sourceSequences[sourceKey]; exists {
			if last == ^uint64(0) || record.Event.SourceSequence != last+1 {
				return Header{}, nil, fmt.Errorf("%w: source sequence mismatch", ErrCorrupt)
			}
		}
		record.Offset = int64(offset)
		records = append(records, record)
		seenEventIDs[record.Event.EventID] = struct{}{}
		sourceSequences[sourceKey] = record.Event.SourceSequence
		previous = record.EventHash
		wantSequence++
		offset += length
	}
	return header, records, nil
}
