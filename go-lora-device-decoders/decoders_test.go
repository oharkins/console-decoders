package decoders_test

import (
	"errors"
	"testing"
	"time"

	decoders "github.com/oharkins/go-lora-device-decoders"
	_ "github.com/oharkins/go-lora-device-decoders/dragino/lht65v1"
)

func TestParseKey(t *testing.T) {
	k, err := decoders.ParseKey("Dragino/LHT65/V1")
	if err != nil {
		t.Fatal(err)
	}
	if k.String() != "dragino/lht65/v1" {
		t.Fatalf("got %s", k)
	}
	if !k.Valid() {
		t.Fatal("expected valid key")
	}
	if _, err := decoders.ParseKey("bad"); !errors.Is(err, decoders.ErrInvalidKey) {
		t.Fatalf("want ErrInvalidKey, got %v", err)
	}
}

func TestMeasurementValidate(t *testing.T) {
	if err := (decoders.Measurement{Name: "temperature", Value: 21.5, Unit: "C"}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (decoders.Measurement{Value: 1, Unit: "V"}).Validate(); err == nil {
		t.Fatal("want error for missing name")
	}
	if err := (decoders.Measurement{Name: "battery_voltage", Value: 3.3}).Validate(); err == nil {
		t.Fatal("want error for missing unit")
	}
}

func TestDecodeResultPipeline(t *testing.T) {
	payload := []byte{0x0B, 0xF2, 0x08, 0xDF, 0x02, 0x32, 0x01, 0x09, 0xC4}
	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	res, err := decoders.DecodeResult("dragino", "lht65", "v1", decoders.Uplink{
		FPort:   2,
		Payload: payload,
		DevEUI:  "0123456789ABCDEF",
		Time:    now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Key.String() != "dragino/lht65/v1" {
		t.Fatalf("key = %s", res.Key)
	}
	if res.DevEUI != "0123456789ABCDEF" {
		t.Fatalf("deveui = %q", res.DevEUI)
	}
	if !res.Time.Equal(now) {
		t.Fatalf("time = %v", res.Time)
	}
	if len(res.Measurements) == 0 {
		t.Fatal("expected measurements for pipeline")
	}
	byName := map[string]decoders.Measurement{}
	for _, m := range res.Measurements {
		if err := m.Validate(); err != nil {
			t.Fatal(err)
		}
		byName[m.Name] = m
	}
	if m, ok := byName["battery_voltage"]; !ok || m.Unit != "V" || m.Value != 3.058 {
		t.Fatalf("battery_voltage = %+v", m)
	}
	if m, ok := byName["temperature"]; !ok || m.Unit != "C" || m.Value != 22.71 {
		t.Fatalf("temperature = %+v", m)
	}
	if m, ok := byName["humidity"]; !ok || m.Unit != "%" || m.Value != 56.2 {
		t.Fatalf("humidity = %+v", m)
	}
	if m, ok := byName["external_temperature"]; !ok || m.Unit != "C" || m.Value != 25.00 {
		t.Fatalf("external_temperature = %+v", m)
	}
}

func TestDecodeNotFound(t *testing.T) {
	_, err := decoders.Decode("nope", "nope", "v1", decoders.Uplink{})
	if !errors.Is(err, decoders.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestListNonEmpty(t *testing.T) {
	if len(decoders.List()) == 0 {
		t.Fatal("expected registered decoders")
	}
}
