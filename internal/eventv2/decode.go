package eventv2

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"unicode/utf8"

	"aegis.local/runtime/internal/event"
)

// DecodeCanonical strictly decodes one complete canonical event v2 value.
func DecodeCanonical(data []byte) (Event, error) {
	if len(data) > MaxCanonicalBytes {
		return Event{}, fmt.Errorf("canonical event exceeds %d bytes", MaxCanonicalBytes)
	}
	reader := binaryReader{data: data}
	domain, err := reader.take(len(CanonicalDomain))
	if err != nil || string(domain) != CanonicalDomain {
		return Event{}, fmt.Errorf("invalid canonical event domain")
	}
	var decoded Event
	if decoded.EncodingVersion, err = reader.u16(); err != nil {
		return Event{}, err
	}
	if decoded.SchemaVersion, err = reader.u16(); err != nil {
		return Event{}, err
	}
	if decoded.RunID, err = reader.string(event.MaxIDBytes); err != nil {
		return Event{}, err
	}
	if decoded.EventID, err = reader.string(event.MaxIDBytes); err != nil {
		return Event{}, err
	}
	if decoded.ParentEventID, err = reader.optionalString(event.MaxIDBytes); err != nil {
		return Event{}, err
	}
	value, err := reader.u16()
	if err != nil {
		return Event{}, err
	}
	decoded.Source = event.Source(value)
	if decoded.SourceInstanceID, err = reader.string(event.MaxOptionalStringBytes); err != nil {
		return Event{}, err
	}
	if decoded.SourceSequence, err = reader.u64(); err != nil {
		return Event{}, err
	}
	if decoded.RecorderSequence, err = reader.u64(); err != nil {
		return Event{}, err
	}
	value, err = reader.u16()
	if err != nil {
		return Event{}, err
	}
	decoded.Kind = event.Kind(value)
	value, err = reader.u16()
	if err != nil {
		return Event{}, err
	}
	decoded.Phase = event.Phase(value)
	if decoded.ProcessID, err = reader.optionalU64(); err != nil {
		return Event{}, err
	}
	if decoded.AgentID, err = reader.optionalString(event.MaxOptionalStringBytes); err != nil {
		return Event{}, err
	}
	if decoded.SourceMonotonicTick, err = reader.optionalU64(); err != nil {
		return Event{}, err
	}
	wall, err := reader.u64()
	if err != nil {
		return Event{}, err
	}
	decoded.ObservedAtUnixNano = int64(wall)
	if decoded.RequestID, err = reader.optionalString(event.MaxOptionalStringBytes); err != nil {
		return Event{}, err
	}
	if decoded.InputHash, err = reader.optionalDigest(); err != nil {
		return Event{}, err
	}
	if decoded.OutputHash, err = reader.optionalDigest(); err != nil {
		return Event{}, err
	}
	if decoded.PayloadHash, err = reader.optionalDigest(); err != nil {
		return Event{}, err
	}
	if decoded.PayloadSize, err = reader.u64(); err != nil {
		return Event{}, err
	}
	if decoded.CapabilityID, err = reader.optionalString(event.MaxOptionalStringBytes); err != nil {
		return Event{}, err
	}
	value, err = reader.u16()
	if err != nil {
		return Event{}, err
	}
	decoded.PolicyDecision = event.PolicyDecision(value)
	value, err = reader.u16()
	if err != nil {
		return Event{}, err
	}
	decoded.SideEffectClass = event.SideEffectClass(value)
	value, err = reader.u16()
	if err != nil {
		return Event{}, err
	}
	decoded.ReplayBehavior = event.ReplayBehavior(value)
	if decoded.IdempotencyKey, err = reader.optionalString(event.MaxOptionalStringBytes); err != nil {
		return Event{}, err
	}
	previous, err := reader.take(len(decoded.PreviousEventHash))
	if err != nil {
		return Event{}, err
	}
	copy(decoded.PreviousEventHash[:], previous)
	attributeCount, err := reader.u32()
	if err != nil {
		return Event{}, err
	}
	if attributeCount > event.MaxAttributes {
		return Event{}, fmt.Errorf("too many attributes")
	}
	decoded.Attributes = make(map[string]string, attributeCount)
	lastKey := []byte(nil)
	for index := uint32(0); index < attributeCount; index++ {
		key, err := reader.string(event.MaxAttributeKeyBytes)
		if err != nil {
			return Event{}, err
		}
		if _, exists := decoded.Attributes[key]; exists {
			return Event{}, fmt.Errorf("duplicate attribute key")
		}
		if lastKey != nil && bytes.Compare(lastKey, []byte(key)) >= 0 {
			return Event{}, fmt.Errorf("attributes are not in canonical order")
		}
		value, err := reader.string(event.MaxAttributeValueBytes)
		if err != nil {
			return Event{}, err
		}
		decoded.Attributes[key] = value
		lastKey = []byte(key)
	}
	if reader.remaining() != 0 {
		return Event{}, fmt.Errorf("trailing canonical event bytes")
	}
	if err := decoded.Validate(); err != nil {
		return Event{}, err
	}
	reencoded, err := Canonical(decoded)
	if err != nil {
		return Event{}, err
	}
	if !bytes.Equal(reencoded, data) {
		return Event{}, fmt.Errorf("noncanonical event encoding")
	}
	return decoded, nil
}

type binaryReader struct {
	data   []byte
	offset int
}

func (r *binaryReader) remaining() int { return len(r.data) - r.offset }
func (r *binaryReader) take(size int) ([]byte, error) {
	if size < 0 || size > r.remaining() {
		return nil, fmt.Errorf("truncated canonical event at byte %d", r.offset)
	}
	value := r.data[r.offset : r.offset+size]
	r.offset += size
	return value, nil
}
func (r *binaryReader) u16() (uint16, error) {
	value, err := r.take(2)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(value), nil
}
func (r *binaryReader) u32() (uint32, error) {
	value, err := r.take(4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(value), nil
}
func (r *binaryReader) u64() (uint64, error) {
	value, err := r.take(8)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(value), nil
}
func (r *binaryReader) string(max int) (string, error) {
	length, err := r.u32()
	if err != nil {
		return "", err
	}
	if uint64(length) > uint64(max) {
		return "", fmt.Errorf("string exceeds %d bytes", max)
	}
	value, err := r.take(int(length))
	if err != nil {
		return "", err
	}
	if !utf8.Valid(value) {
		return "", fmt.Errorf("string is not valid UTF-8")
	}
	return string(value), nil
}
func (r *binaryReader) presence() (bool, error) {
	value, err := r.take(1)
	if err != nil {
		return false, err
	}
	switch value[0] {
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("invalid optional presence byte %d", value[0])
	}
}
func (r *binaryReader) optionalString(max int) (*string, error) {
	present, err := r.presence()
	if err != nil || !present {
		return nil, err
	}
	value, err := r.string(max)
	return &value, err
}
func (r *binaryReader) optionalU64() (*uint64, error) {
	present, err := r.presence()
	if err != nil || !present {
		return nil, err
	}
	value, err := r.u64()
	return &value, err
}
func (r *binaryReader) optionalDigest() (*event.Digest, error) {
	present, err := r.presence()
	if err != nil || !present {
		return nil, err
	}
	value, err := r.take(32)
	if err != nil {
		return nil, err
	}
	var digest event.Digest
	copy(digest[:], value)
	return &digest, nil
}
