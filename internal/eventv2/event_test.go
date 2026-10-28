package eventv2

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"

	"aegis.local/runtime/internal/event"
)

func pointer[T any](value T) *T { return &value }

func sampleEvent() Event {
	return Event{
		EncodingVersion:  EncodingVersion,
		SchemaVersion:    SchemaVersion,
		RunID:            "run-1",
		EventID:          "event-1",
		Source:           event.SourceRecorder,
		SourceInstanceID: "recorder-1",
		SourceSequence:   1,
		RecorderSequence: 1,
		Kind:             event.KindRunStarted,
		Phase:            event.PhaseStart,
		PolicyDecision:   event.PolicyDecisionNone,
		SideEffectClass:  event.SideEffectClassNone,
		ReplayBehavior:   event.ReplayBehaviorUnspecified,
		Attributes:       map[string]string{},
	}
}

func TestCanonicalLayoutAndDomains(t *testing.T) {
	e := sampleEvent()
	canonical, err := Canonical(e)
	if err != nil {
		t.Fatal(err)
	}
	if len(CanonicalDomain) != 14 || !bytes.HasPrefix(canonical, []byte(CanonicalDomain)) {
		t.Fatal("canonical domain changed")
	}
	if len(HashDomain) != 19 {
		t.Fatal("hash domain changed")
	}
	first, err := Hash(e)
	if err != nil {
		t.Fatal(err)
	}
	e.PreviousEventHash[31] = 1
	second, err := Hash(e)
	if err != nil || first == second {
		t.Fatal("previous hash is not covered by event v2")
	}
}

func TestAttributeOrderIsCanonicalAndNonMutating(t *testing.T) {
	e := sampleEvent()
	e.Attributes = map[string]string{"é": "unicode", "b": "2", "a": "1"}
	before := map[string]string{"é": "unicode", "b": "2", "a": "1"}
	first, err := Canonical(e)
	if err != nil {
		t.Fatal(err)
	}
	e.Attributes = map[string]string{"a": "1", "é": "unicode", "b": "2"}
	second, err := Canonical(e)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("attribute insertion order changed canonical bytes")
	}
	if !reflect.DeepEqual(before, e.Attributes) {
		t.Fatal("canonical encoding mutated attributes")
	}
}

func TestOptionalAbsenceAndPresenceAreDistinct(t *testing.T) {
	e := sampleEvent()
	absent, err := Canonical(e)
	if err != nil {
		t.Fatal(err)
	}
	e.AgentID = pointer("")
	if _, err := Canonical(e); err == nil {
		t.Fatal("accepted present empty agent ID")
	}
	e.AgentID = pointer("agent-1")
	present, err := Canonical(e)
	if err != nil || bytes.Equal(absent, present) {
		t.Fatal("optional presence was not encoded")
	}
}

func TestValidationBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Event)
	}{
		{"encoding", func(e *Event) { e.EncodingVersion = 1 }},
		{"schema", func(e *Event) { e.SchemaVersion = 1 }},
		{"run", func(e *Event) { e.RunID = "../run" }},
		{"event", func(e *Event) { e.EventID = "" }},
		{"self parent", func(e *Event) { e.ParentEventID = pointer(e.EventID) }},
		{"source instance", func(e *Event) { e.SourceInstanceID = "" }},
		{"source sequence", func(e *Event) { e.SourceSequence = 0 }},
		{"recorder sequence", func(e *Event) { e.RecorderSequence = 0 }},
		{"source enum", func(e *Event) { e.Source = 0 }},
		{"kind enum", func(e *Event) { e.Kind = 0 }},
		{"process zero", func(e *Event) { e.ProcessID = pointer(uint64(0)) }},
		{"agent long", func(e *Event) { e.AgentID = pointer(strings.Repeat("x", 257)) }},
		{"payload size no hash", func(e *Event) { e.PayloadSize = 1 }},
		{"payload too large", func(e *Event) { e.PayloadHash = pointer(event.Digest{}); e.PayloadSize = event.MaxPayloadBytes + 1 }},
		{"attribute key", func(e *Event) { e.Attributes[""] = "x" }},
		{"attribute value", func(e *Event) { e.Attributes["x"] = strings.Repeat("x", event.MaxAttributeValueBytes+1) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e := sampleEvent()
			test.change(&e)
			if err := e.Validate(); err == nil {
				t.Fatal("accepted invalid event")
			}
		})
	}
}

func TestValidRichBoundaries(t *testing.T) {
	e := sampleEvent()
	e.ParentEventID = pointer("parent-1")
	e.Source = event.SourceKernel
	e.SourceInstanceID = strings.Repeat("s", event.MaxOptionalStringBytes)
	e.SourceSequence = math.MaxUint64
	e.RecorderSequence = math.MaxUint64
	e.Kind = event.KindCapabilityDenied
	e.Phase = event.PhaseInstant
	e.ProcessID = pointer(uint64(math.MaxUint64))
	e.AgentID = pointer(strings.Repeat("a", event.MaxOptionalStringBytes))
	e.SourceMonotonicTick = pointer(uint64(0))
	e.ObservedAtUnixNano = math.MinInt64
	e.RequestID = pointer(strings.Repeat("r", event.MaxOptionalStringBytes))
	e.InputHash = pointer(event.Digest{1})
	e.OutputHash = pointer(event.Digest{2})
	e.PayloadHash = pointer(event.Digest{3})
	e.PayloadSize = event.MaxPayloadBytes
	e.CapabilityID = pointer(strings.Repeat("c", event.MaxOptionalStringBytes))
	e.PolicyDecision = event.PolicyDecisionDeny
	e.SideEffectClass = event.SideEffectClassRead
	e.ReplayBehavior = event.ReplayBehaviorRecordedResult
	e.IdempotencyKey = pointer(strings.Repeat("i", event.MaxOptionalStringBytes))
	for index := 0; index < event.MaxAttributes; index++ {
		e.Attributes[string(rune('A'+index))] = ""
	}
	if _, err := Canonical(e); err != nil {
		t.Fatal(err)
	}
}

func TestEveryLogicalFieldChangesHash(t *testing.T) {
	base := sampleEvent()
	base.ParentEventID = pointer("parent-1")
	base.ProcessID = pointer(uint64(7))
	base.AgentID = pointer("agent-1")
	base.SourceMonotonicTick = pointer(uint64(8))
	base.RequestID = pointer("request-1")
	base.InputHash = pointer(event.Digest{1})
	base.OutputHash = pointer(event.Digest{2})
	base.PayloadHash = pointer(event.Digest{3})
	base.PayloadSize = 4
	base.CapabilityID = pointer("cap-1")
	base.IdempotencyKey = pointer("retry-1")
	base.PreviousEventHash = event.Digest{4}
	base.Attributes = map[string]string{"key": "value"}
	want, err := Hash(base)
	if err != nil {
		t.Fatal(err)
	}

	changes := []struct {
		name   string
		change func(*Event)
	}{
		{"run", func(e *Event) { e.RunID = "run-2" }},
		{"event", func(e *Event) { e.EventID = "event-2" }},
		{"parent", func(e *Event) { e.ParentEventID = pointer("parent-2") }},
		{"source", func(e *Event) { e.Source = event.SourceKernel }},
		{"source instance", func(e *Event) { e.SourceInstanceID = "recorder-2" }},
		{"source sequence", func(e *Event) { e.SourceSequence++ }},
		{"recorder sequence", func(e *Event) { e.RecorderSequence++ }},
		{"kind", func(e *Event) { e.Kind = event.KindRunCompleted }},
		{"phase", func(e *Event) { e.Phase = event.PhaseEnd }},
		{"process", func(e *Event) { e.ProcessID = pointer(uint64(9)) }},
		{"agent", func(e *Event) { e.AgentID = pointer("agent-2") }},
		{"monotonic", func(e *Event) { e.SourceMonotonicTick = pointer(uint64(9)) }},
		{"wall clock", func(e *Event) { e.ObservedAtUnixNano++ }},
		{"request", func(e *Event) { e.RequestID = pointer("request-2") }},
		{"input", func(e *Event) { e.InputHash = pointer(event.Digest{5}) }},
		{"output", func(e *Event) { e.OutputHash = pointer(event.Digest{6}) }},
		{"payload hash", func(e *Event) { e.PayloadHash = pointer(event.Digest{7}) }},
		{"payload size", func(e *Event) { e.PayloadSize++ }},
		{"capability", func(e *Event) { e.CapabilityID = pointer("cap-2") }},
		{"decision", func(e *Event) { e.PolicyDecision = event.PolicyDecisionAllow }},
		{"effect", func(e *Event) { e.SideEffectClass = event.SideEffectClassPure }},
		{"replay", func(e *Event) { e.ReplayBehavior = event.ReplayBehaviorReexecute }},
		{"idempotency", func(e *Event) { e.IdempotencyKey = pointer("retry-2") }},
		{"previous", func(e *Event) { e.PreviousEventHash = event.Digest{8} }},
		{"attribute", func(e *Event) { e.Attributes = map[string]string{"key": "changed"} }},
	}
	for _, change := range changes {
		t.Run(change.name, func(t *testing.T) {
			candidate := base
			change.change(&candidate)
			got, err := Hash(candidate)
			if err != nil {
				t.Fatal(err)
			}
			if got == want {
				t.Fatal("logical field change did not change hash")
			}
		})
	}
}

func TestCanonicalDecodeRoundTripAndRejections(t *testing.T) {
	e := sampleEvent()
	e.AgentID = pointer("agent-1")
	e.Attributes = map[string]string{"a": "1", "é": "世界"}
	canonical, err := Canonical(e)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeCanonical(canonical)
	if err != nil || !reflect.DeepEqual(decoded, e) {
		t.Fatalf("round trip failed: %+v, %v", decoded, err)
	}

	for name, candidate := range map[string][]byte{
		"truncated": append([]byte(nil), canonical[:len(canonical)-1]...),
		"trailing":  append(append([]byte(nil), canonical...), 0),
		"domain":    append([]byte{'X'}, canonical[1:]...),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodeCanonical(candidate); err == nil {
				t.Fatal("accepted invalid canonical bytes")
			}
		})
	}

	// Parent presence follows run/event strings. Only 0 and 1 are legal.
	invalidPresence := append([]byte(nil), canonical...)
	parentPresenceOffset := len(CanonicalDomain) + 2 + 2 + 4 + len(e.RunID) + 4 + len(e.EventID)
	invalidPresence[parentPresenceOffset] = 2
	if _, err := DecodeCanonical(invalidPresence); err == nil {
		t.Fatal("accepted invalid optional presence byte")
	}
}
