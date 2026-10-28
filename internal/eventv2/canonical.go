package eventv2

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"

	"aegis.local/runtime/internal/event"
)

const (
	CanonicalDomain = "AEGIS-EVENT-V2"
	HashDomain      = "AEGIS-EVENT-HASH-V2"
)

// Canonical returns the exact event bytes covered by Hash.
func Canonical(e Event) ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	encoder := binaryEncoder{bytes: make([]byte, 0, 256)}
	encoder.bytes = append(encoder.bytes, CanonicalDomain...)
	encoder.u16(e.EncodingVersion)
	encoder.u16(e.SchemaVersion)
	encoder.string(e.RunID)
	encoder.string(e.EventID)
	encoder.optionalString(e.ParentEventID)
	encoder.u16(uint16(e.Source))
	encoder.string(e.SourceInstanceID)
	encoder.u64(e.SourceSequence)
	encoder.u64(e.RecorderSequence)
	encoder.u16(uint16(e.Kind))
	encoder.u16(uint16(e.Phase))
	encoder.optionalU64(e.ProcessID)
	encoder.optionalString(e.AgentID)
	encoder.optionalU64(e.SourceMonotonicTick)
	encoder.u64(uint64(e.ObservedAtUnixNano))
	encoder.optionalString(e.RequestID)
	encoder.optionalDigest(e.InputHash)
	encoder.optionalDigest(e.OutputHash)
	encoder.optionalDigest(e.PayloadHash)
	encoder.u64(e.PayloadSize)
	encoder.optionalString(e.CapabilityID)
	encoder.u16(uint16(e.PolicyDecision))
	encoder.u16(uint16(e.SideEffectClass))
	encoder.u16(uint16(e.ReplayBehavior))
	encoder.optionalString(e.IdempotencyKey)
	encoder.bytes = append(encoder.bytes, e.PreviousEventHash[:]...)

	keys := make([]string, 0, len(e.Attributes))
	for key := range e.Attributes {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	encoder.u32(uint32(len(keys)))
	for _, key := range keys {
		encoder.string(key)
		encoder.string(e.Attributes[key])
	}
	return encoder.bytes, nil
}

// Hash computes the domain-separated v2 event hash.
func Hash(e Event) (event.Digest, error) {
	canonical, err := Canonical(e)
	if err != nil {
		return event.Digest{}, err
	}
	hasher := sha256.New()
	_, _ = hasher.Write([]byte(HashDomain))
	_, _ = hasher.Write(canonical)
	var digest event.Digest
	copy(digest[:], hasher.Sum(nil))
	return digest, nil
}

type binaryEncoder struct{ bytes []byte }

func (e *binaryEncoder) u16(value uint16) { e.bytes = binary.BigEndian.AppendUint16(e.bytes, value) }
func (e *binaryEncoder) u32(value uint32) { e.bytes = binary.BigEndian.AppendUint32(e.bytes, value) }
func (e *binaryEncoder) u64(value uint64) { e.bytes = binary.BigEndian.AppendUint64(e.bytes, value) }
func (e *binaryEncoder) string(value string) {
	e.u32(uint32(len(value)))
	e.bytes = append(e.bytes, value...)
}
func (e *binaryEncoder) optionalString(value *string) {
	if value == nil {
		e.bytes = append(e.bytes, 0)
		return
	}
	e.bytes = append(e.bytes, 1)
	e.string(*value)
}
func (e *binaryEncoder) optionalU64(value *uint64) {
	if value == nil {
		e.bytes = append(e.bytes, 0)
		return
	}
	e.bytes = append(e.bytes, 1)
	e.u64(*value)
}
func (e *binaryEncoder) optionalDigest(value *event.Digest) {
	if value == nil {
		e.bytes = append(e.bytes, 0)
		return
	}
	e.bytes = append(e.bytes, 1)
	e.bytes = append(e.bytes, value[:]...)
}
