// Package eventv2 defines the cross-layer Aegis event version-two contract.
// Version one remains in internal/event and is not reinterpreted by this package.
package eventv2

import (
	"fmt"
	"unicode/utf8"

	"aegis.local/runtime/internal/event"
)

const (
	EncodingVersion   uint16 = 2
	SchemaVersion     uint16 = 2
	MaxCanonicalBytes        = 128 << 10
)

// Event is the complete logical content covered by the v2 event hash. EventHash,
// segment framing, record checksums, and signatures deliberately live outside it.
type Event struct {
	EncodingVersion     uint16                `json:"encoding_version"`
	SchemaVersion       uint16                `json:"schema_version"`
	RunID               string                `json:"run_id"`
	EventID             string                `json:"event_id"`
	ParentEventID       *string               `json:"parent_event_id,omitempty"`
	Source              event.Source          `json:"source"`
	SourceInstanceID    string                `json:"source_instance_id"`
	SourceSequence      uint64                `json:"source_sequence"`
	RecorderSequence    uint64                `json:"recorder_sequence"`
	Kind                event.Kind            `json:"kind"`
	Phase               event.Phase           `json:"phase"`
	ProcessID           *uint64               `json:"process_id,omitempty"`
	AgentID             *string               `json:"agent_id,omitempty"`
	SourceMonotonicTick *uint64               `json:"source_monotonic_tick,omitempty"`
	ObservedAtUnixNano  int64                 `json:"observed_at_unix_nano"`
	RequestID           *string               `json:"request_id,omitempty"`
	InputHash           *event.Digest         `json:"input_hash,omitempty"`
	OutputHash          *event.Digest         `json:"output_hash,omitempty"`
	PayloadHash         *event.Digest         `json:"payload_hash,omitempty"`
	PayloadSize         uint64                `json:"payload_size"`
	CapabilityID        *string               `json:"capability_id,omitempty"`
	PolicyDecision      event.PolicyDecision  `json:"policy_decision"`
	SideEffectClass     event.SideEffectClass `json:"side_effect_class"`
	ReplayBehavior      event.ReplayBehavior  `json:"replay_behavior"`
	IdempotencyKey      *string               `json:"idempotency_key,omitempty"`
	PreviousEventHash   event.Digest          `json:"previous_event_hash"`
	Attributes          map[string]string     `json:"attributes"`
}

func validString(value string, min, max int) bool {
	return len(value) >= min && len(value) <= max && utf8.ValidString(value)
}

// Validate checks the self-contained v2 contract. Chain continuity, source
// sequence continuity, and parent existence require segment context.
func (e Event) Validate() error {
	if e.EncodingVersion != EncodingVersion {
		return fmt.Errorf("unsupported encoding_version %d", e.EncodingVersion)
	}
	if e.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported schema_version %d", e.SchemaVersion)
	}
	if err := event.ValidateID(e.RunID); err != nil {
		return fmt.Errorf("invalid run_id")
	}
	if err := event.ValidateID(e.EventID); err != nil {
		return fmt.Errorf("invalid event_id")
	}
	if e.ParentEventID != nil {
		if event.ValidateID(*e.ParentEventID) != nil || *e.ParentEventID == e.EventID {
			return fmt.Errorf("invalid parent_event_id")
		}
	}
	if !validString(e.SourceInstanceID, 1, event.MaxOptionalStringBytes) {
		return fmt.Errorf("invalid source_instance_id")
	}
	if e.SourceSequence == 0 || e.RecorderSequence == 0 {
		return fmt.Errorf("source and recorder sequences must be positive")
	}
	if !e.Source.Valid() || !e.Kind.Valid() || !e.Phase.Valid() ||
		!e.PolicyDecision.Valid() || !e.SideEffectClass.Valid() || !e.ReplayBehavior.Valid() {
		return fmt.Errorf("unknown required enum")
	}
	if e.ProcessID != nil && *e.ProcessID == 0 {
		return fmt.Errorf("process_id must be positive when present")
	}
	for _, optional := range []struct {
		name  string
		value *string
	}{
		{"agent_id", e.AgentID},
		{"request_id", e.RequestID},
		{"capability_id", e.CapabilityID},
		{"idempotency_key", e.IdempotencyKey},
	} {
		if optional.value != nil && !validString(*optional.value, 1, event.MaxOptionalStringBytes) {
			return fmt.Errorf("invalid %s", optional.name)
		}
	}
	if e.PayloadSize > event.MaxPayloadBytes || e.PayloadHash == nil && e.PayloadSize != 0 {
		return fmt.Errorf("invalid payload reference size")
	}
	if len(e.Attributes) > event.MaxAttributes {
		return fmt.Errorf("too many attributes")
	}
	total := 0
	for key, value := range e.Attributes {
		if !validString(key, 1, event.MaxAttributeKeyBytes) ||
			!validString(value, 0, event.MaxAttributeValueBytes) {
			return fmt.Errorf("invalid attribute length or UTF-8")
		}
		total += len(key) + len(value)
	}
	if total > event.MaxAttributeTotalBytes {
		return fmt.Errorf("attribute byte budget exceeded")
	}
	return nil
}
