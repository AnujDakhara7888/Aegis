package segment

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"aegis.local/runtime/internal/event"
	"aegis.local/runtime/internal/eventv2"
)

type segmentFixture struct {
	Scope    string `json:"scope"`
	Segments []struct {
		Header struct {
			RunID                 string       `json:"run_id"`
			SegmentNumber         uint32       `json:"segment_number"`
			FirstRecorderSequence uint64       `json:"first_recorder_sequence"`
			PreviousEventHash     event.Digest `json:"previous_event_hash"`
			CreatedAtUnixNano     int64        `json:"created_at_unix_nano"`
		} `json:"header"`
		HeaderHex string `json:"header_hex"`
		Records   []struct {
			Event     eventv2.Event `json:"event"`
			EventHash event.Digest  `json:"event_hash"`
			Offset    int64         `json:"offset"`
			Length    int64         `json:"length"`
		} `json:"records"`
		SegmentHex string `json:"segment_hex"`
	} `json:"segments"`
}

func fixtureBytes(t *testing.T, encoded string) []byte {
	t.Helper()
	data, err := hex.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestPermanentSegmentVectors(t *testing.T) {
	paths, err := filepath.Glob("../../testdata/segment-v2/*.json")
	if err != nil || len(paths) != 3 {
		t.Fatalf("expected three permanent segment fixtures: %v, %v", paths, err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var fixture segmentFixture
			if err := json.Unmarshal(data, &fixture); err != nil {
				t.Fatal(err)
			}
			var images [][]byte
			for _, vector := range fixture.Segments {
				wantHeader := Header(vector.Header)
				encoded, err := EncodeHeader(wantHeader)
				if err != nil || !bytes.Equal(encoded, fixtureBytes(t, vector.HeaderHex)) {
					t.Fatalf("header bytes changed: %v", err)
				}
				for _, want := range vector.Records {
					framed, err := EncodeRecord(want.Event)
					if err != nil || int64(len(framed)) != want.Length || int64(len(encoded)) != want.Offset {
						t.Fatalf("record framing changed: %v", err)
					}
					encoded = append(encoded, framed...)
				}
				image := fixtureBytes(t, vector.SegmentHex)
				if !bytes.Equal(encoded, image) {
					t.Fatal("segment bytes changed")
				}
				header, records, err := Verify(image)
				if err != nil || header != wantHeader || len(records) != len(vector.Records) {
					t.Fatalf("fixture did not verify: %v", err)
				}
				for index, record := range records {
					want := vector.Records[index]
					if !reflect.DeepEqual(record.Event, want.Event) || record.EventHash != want.EventHash ||
						record.Offset != want.Offset || record.Length != want.Length {
						t.Fatalf("decoded record %d changed", index)
					}
				}
				images = append(images, image)
			}
			if fixture.Scope == "run" {
				verified, err := VerifyRun(fixture.Segments[0].Header.RunID, images)
				if err != nil || len(verified) != len(images) {
					t.Fatalf("fixture run did not verify: %v", err)
				}
			} else if fixture.Scope != "segment" {
				t.Fatal("unknown fixture scope")
			}
		})
	}
}
