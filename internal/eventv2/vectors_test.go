package eventv2

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPermanentGoldenVectors(t *testing.T) {
	type fixture struct {
		Name         string          `json:"name"`
		Event        json.RawMessage `json:"event"`
		CanonicalHex string          `json:"canonical_hex"`
		EventHash    string          `json:"event_hash"`
	}
	paths, err := filepath.Glob("../../testdata/canonical-v2/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 3 {
		t.Fatalf("expected three permanent event v2 vectors, got %d", len(paths))
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var vector fixture
			if err := json.Unmarshal(data, &vector); err != nil {
				t.Fatal(err)
			}
			var logical Event
			if err := json.Unmarshal(vector.Event, &logical); err != nil {
				t.Fatal(err)
			}
			canonical, err := Canonical(logical)
			if err != nil {
				t.Fatal(err)
			}
			if got := hex.EncodeToString(canonical); got != vector.CanonicalHex {
				t.Fatalf("canonical bytes changed\ngot:  %s\nwant: %s", got, vector.CanonicalHex)
			}
			hash, err := Hash(logical)
			if err != nil {
				t.Fatal(err)
			}
			if hash.String() != vector.EventHash {
				t.Fatalf("event hash changed: got %s want %s", hash, vector.EventHash)
			}
		})
	}
}
