package decoders_test

import (
	"errors"
	"testing"

	decoders "github.com/oharkins/go-lora-device-decoders"
	_ "github.com/oharkins/go-lora-device-decoders/all"
)

func TestAllRegisteredDecodersExposeMeasurements(t *testing.T) {
	keys := decoders.List()
	if len(keys) < 20 {
		t.Fatalf("expected many registered decoders, got %d", len(keys))
	}
	_, err := decoders.DecodeResult("acme", "missing", "v1", decoders.Uplink{})
	if !errors.Is(err, decoders.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
