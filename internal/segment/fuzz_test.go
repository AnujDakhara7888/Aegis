package segment

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func fuzzFixtures(f *testing.F) []segmentFixture {
	f.Helper()
	paths, err := filepath.Glob("../../testdata/segment-v2/*.json")
	if err != nil || len(paths) != 3 {
		f.Fatalf("expected three permanent segment fixtures: %v", err)
	}
	var fixtures []segmentFixture
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		var fixture segmentFixture
		if err := json.Unmarshal(data, &fixture); err != nil {
			f.Fatal(err)
		}
		fixtures = append(fixtures, fixture)
	}
	return fixtures
}

func fuzzBytes(f *testing.F, encoded string) []byte {
	f.Helper()
	data, err := hex.DecodeString(encoded)
	if err != nil {
		f.Fatal(err)
	}
	return data
}

func requireFrameError(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrCorrupt) && !errors.Is(err, ErrTruncated) {
		t.Fatalf("unclassified frame error: %v", err)
	}
}

func FuzzDecodeHeader(f *testing.F) {
	f.Add([]byte{})
	for _, fixture := range fuzzFixtures(f) {
		for _, image := range fixture.Segments {
			data := fuzzBytes(f, image.HeaderHex)
			f.Add(data)
			f.Add(data[:len(data)-1])
			f.Add(fuzzBytes(f, image.SegmentHex))
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		before := bytes.Clone(data)
		header, n, err := DecodeHeader(data)
		if !bytes.Equal(data, before) {
			t.Fatal("header decoder mutated input")
		}
		if err != nil {
			requireFrameError(t, err)
			if header != (Header{}) || n != 0 {
				t.Fatal("header decoder returned partial result on error")
			}
			return
		}
		if n <= 0 || n > len(data) || n > MaxHeaderBytes {
			t.Fatalf("invalid consumed header length: %d", n)
		}
		encoded, err := EncodeHeader(header)
		if err != nil || !bytes.Equal(encoded, before[:n]) {
			t.Fatalf("accepted header did not reproduce exact bytes: %v", err)
		}
	})
}

func FuzzDecodeRecord(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff})
	for _, fixture := range fuzzFixtures(f) {
		for _, image := range fixture.Segments {
			data := fuzzBytes(f, image.SegmentHex)
			for _, record := range image.Records {
				frame := data[record.Offset : record.Offset+record.Length]
				f.Add(frame)
				f.Add(frame[:len(frame)-1])
				f.Add(append(bytes.Clone(frame), 0))
			}
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		checkRecordRoundTrip(t, data)
		// A second candidate refreshes only the checksum, allowing mutations past
		// the CRC barrier into canonical decoding and hash validation. Raw input
		// is always checked as well; no production acceptance rule is bypassed.
		if len(data) >= 8 {
			body := uint64(binary.BigEndian.Uint32(data[:4]))
			if body >= 32 && body <= MaxRecordBody && body+8 <= uint64(len(data)) {
				candidate := bytes.Clone(data)
				end := int(body) + 4
				binary.BigEndian.PutUint32(candidate[end:end+4], crc32.Checksum(candidate[:end], crcTable))
				checkRecordRoundTrip(t, candidate)
			}
		}
	})
}

func checkRecordRoundTrip(t *testing.T, data []byte) {
	t.Helper()
	before := bytes.Clone(data)
	record, n, err := DecodeRecord(data)
	if !bytes.Equal(data, before) {
		t.Fatal("record decoder mutated input")
	}
	if err != nil {
		requireFrameError(t, err)
		if !reflect.DeepEqual(record, Record{}) || n != 0 {
			t.Fatal("record decoder returned partial result on error")
		}
		return
	}
	if n <= 0 || n > len(data) || n > MaxRecordBody+8 || record.Length != int64(n) || record.Offset != 0 {
		t.Fatalf("invalid record location: %+v, consumed %d", record, n)
	}
	encoded, err := EncodeRecord(record.Event)
	if err != nil || !bytes.Equal(encoded, before[:n]) {
		t.Fatalf("accepted record did not reproduce exact bytes: %v", err)
	}
}

func FuzzVerifyRunTail(f *testing.F) {
	f.Add("run-1", []byte{}, []byte{}, []byte{})
	for _, fixture := range fuzzFixtures(f) {
		if fixture.Scope != "run" {
			continue // The counter-boundary fixture is not a complete run.
		}
		var images [3][]byte
		for index, image := range fixture.Segments {
			images[index] = fuzzBytes(f, image.SegmentHex)
			f.Add(image.Header.RunID, images[0], images[1], images[2])
			// Seed complete and incomplete frame boundaries in each final image.
			for _, record := range image.Records {
				for _, cut := range []int64{record.Offset, record.Offset + 1, record.Offset + 4, record.Offset + record.Length - 1} {
					candidate := images
					candidate[index] = candidate[index][:cut]
					f.Add(image.Header.RunID, candidate[0], candidate[1], candidate[2])
				}
			}
		}
	}
	f.Fuzz(func(t *testing.T, runID string, first, second, third []byte) {
		images := [][]byte{first}
		if len(second) > 0 || len(third) > 0 {
			images = append(images, second)
		}
		if len(third) > 0 {
			images = append(images, third)
		}
		before := cloneImages(images)
		strict, strictErr := VerifyRun(runID, images)
		inspection, tailErr := InspectTail(runID, images)
		if !reflect.DeepEqual(images, before) {
			t.Fatal("run verification or inspection mutated input")
		}
		if strictErr != nil {
			requireFrameError(t, strictErr)
			if strict != nil {
				t.Fatal("strict verifier returned partial result on error")
			}
		} else if tailErr != nil || inspection.IncompleteTailBytes != 0 || !reflect.DeepEqual(strict, inspection.Segments) {
			t.Fatalf("complete run and tail inspection disagree: %v", tailErr)
		}
		if tailErr != nil {
			requireFrameError(t, tailErr)
			if !reflect.DeepEqual(inspection, TailInspection{}) {
				t.Fatal("tail inspector returned partial result on error")
			}
			return
		}
		last := images[len(images)-1]
		boundary := inspection.FinalSegmentBytes
		if boundary <= 0 || boundary > int64(len(last)) || inspection.IncompleteTailBytes != int64(len(last))-boundary {
			t.Fatalf("invalid retained boundary: %+v", inspection)
		}
		prefix := append([][]byte(nil), images...)
		prefix[len(prefix)-1] = last[:boundary]
		verified, err := VerifyRun(runID, prefix)
		if err != nil || !reflect.DeepEqual(verified, inspection.Segments) {
			t.Fatalf("inspected prefix did not strictly verify: %v", err)
		}
		if inspection.IncompleteTailBytes > 0 {
			if _, _, err := DecodeRecord(last[boundary:]); !errors.Is(err, ErrTruncated) || !errors.Is(strictErr, ErrTruncated) {
				t.Fatal("discarded suffix was not an incomplete final record")
			}
		}
		for index, image := range verified {
			encoded, err := EncodeHeader(image.Header)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range image.Records {
				frame, err := EncodeRecord(record.Event)
				if err != nil || record.Offset != int64(len(encoded)) || record.Length != int64(len(frame)) {
					t.Fatalf("invalid verified record location: %v", err)
				}
				encoded = append(encoded, frame...)
			}
			if !bytes.Equal(encoded, prefix[index]) {
				t.Fatal("verified records did not cover exact retained bytes")
			}
		}
	})
}
