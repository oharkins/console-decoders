package decoders

import (
	"errors"
	"fmt"
)

// Sentinel errors for common failure modes. Use errors.Is to match them.
var (
	ErrNotFound     = errors.New("decoders: decoder not found")
	ErrShortPayload = errors.New("decoders: payload too short")
	ErrInvalidKey   = errors.New("decoders: invalid key")
)

// NotFoundError is returned when no decoder is registered for a key.
type NotFoundError struct {
	Key Key
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("decoders: no decoder registered for %s", e.Key)
}

func (e *NotFoundError) Is(target error) bool {
	return target == ErrNotFound
}

// ShortPayloadError is returned when a payload does not meet the minimum length.
type ShortPayloadError struct {
	Decoder string
	Got     int
	Want    int // 0 means "at least WantMin"
	WantMin int
}

func (e *ShortPayloadError) Error() string {
	if e.Want > 0 {
		return fmt.Sprintf("%s: payload too short: %d bytes (want %d)", e.Decoder, e.Got, e.Want)
	}
	if e.WantMin > 0 {
		return fmt.Sprintf("%s: payload too short: %d bytes (want >= %d)", e.Decoder, e.Got, e.WantMin)
	}
	return fmt.Sprintf("%s: payload too short: %d bytes", e.Decoder, e.Got)
}

func (e *ShortPayloadError) Is(target error) bool {
	return target == ErrShortPayload
}

// ShortPayload builds a ShortPayloadError with a minimum length.
func ShortPayload(decoder string, got, wantMin int) error {
	return &ShortPayloadError{Decoder: decoder, Got: got, WantMin: wantMin}
}

// ExactPayload builds a ShortPayloadError for an exact expected length.
func ExactPayload(decoder string, got, want int) error {
	return &ShortPayloadError{Decoder: decoder, Got: got, Want: want}
}
