// Package decoders provides a registry of LoRaWAN payload decoders keyed by
// manufacturer, product, and version.
//
// For sensor pipelines, prefer DecodeResult: it returns a Result envelope with
// required Key fields and a flat []Measurement list when the decoder Data
// implements Measurable.
package decoders

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Uplink is the input to a decoder.
//
// FPort and Payload are required for decoding. DevEUI and Time are optional
// pipeline context: decoders ignore them, but DecodeResult copies them onto
// the returned Result.
type Uplink struct {
	FPort   uint8
	Payload []byte

	// DevEUI is the device identity from the network server, when known.
	DevEUI string
	// Time is the receive / event timestamp from the network server, when known.
	Time time.Time
}

// Decoder decodes a raw uplink into a typed struct. The returned value must
// be JSON-marshalable. Prefer returning a pointer to a Data struct that
// implements Measurable.
type Decoder interface {
	Decode(u Uplink) (any, error)
}

// DecoderFunc adapts a function to the Decoder interface.
type DecoderFunc func(u Uplink) (any, error)

func (f DecoderFunc) Decode(u Uplink) (any, error) { return f(u) }

// Key identifies a decoder: manufacturer/product/version.
// All three fields are required and stored lowercase.
type Key struct {
	Manufacturer string `json:"manufacturer"`
	Product      string `json:"product"`
	Version      string `json:"version"`
}

func (k Key) String() string {
	return fmt.Sprintf("%s/%s/%s", k.Manufacturer, k.Product, k.Version)
}

// Valid reports whether all required key parts are non-empty.
func (k Key) Valid() bool {
	return k.Manufacturer != "" && k.Product != "" && k.Version != ""
}

// ParseKey parses "manufacturer/product/version".
func ParseKey(s string) (Key, error) {
	parts := strings.Split(s, "/")
	if len(parts) != 3 {
		return Key{}, fmt.Errorf("%w: %q: want manufacturer/product/version", ErrInvalidKey, s)
	}
	k := Key{normalize(parts[0]), normalize(parts[1]), normalize(parts[2])}
	if !k.Valid() {
		return Key{}, fmt.Errorf("%w: %q: manufacturer, product, and version are required", ErrInvalidKey, s)
	}
	return k, nil
}

func normalize(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// Result is the pipeline-facing envelope from DecodeResult.
//
// Key is always populated. Measurements is populated when Data implements
// Measurable; otherwise it is nil and callers should use Data directly.
type Result struct {
	Key          Key           `json:"key"`
	DevEUI       string        `json:"deveui,omitempty"`
	Time         time.Time     `json:"time,omitempty"`
	FPort        uint8         `json:"fport"`
	Data         any           `json:"data"`
	Measurements []Measurement `json:"measurements,omitempty"`
}

var (
	mu       sync.RWMutex
	registry = map[Key]Decoder{}
)

// Register adds a decoder. Panics on duplicate registration or empty key
// parts — intended to be called from package init().
func Register(manufacturer, product, version string, d Decoder) {
	k := Key{normalize(manufacturer), normalize(product), normalize(version)}
	if !k.Valid() {
		panic("decoders: manufacturer, product, and version are required")
	}
	if d == nil {
		panic(fmt.Sprintf("decoders: nil decoder for %s", k))
	}
	mu.Lock()
	defer mu.Unlock()
	if _, dup := registry[k]; dup {
		panic(fmt.Sprintf("decoders: duplicate registration for %s", k))
	}
	registry[k] = d
}

// Get returns the decoder for manufacturer/product/version.
func Get(manufacturer, product, version string) (Decoder, bool) {
	mu.RLock()
	defer mu.RUnlock()
	d, ok := registry[Key{normalize(manufacturer), normalize(product), normalize(version)}]
	return d, ok
}

// Decode is a convenience wrapper: look up and decode in one call.
// Prefer DecodeResult when feeding a sensor pipeline.
func Decode(manufacturer, product, version string, u Uplink) (any, error) {
	k := Key{normalize(manufacturer), normalize(product), normalize(version)}
	d, ok := Get(k.Manufacturer, k.Product, k.Version)
	if !ok {
		return nil, &NotFoundError{Key: k}
	}
	return d.Decode(u)
}

// DecodeResult looks up a decoder, runs it, and wraps the outcome in Result.
// When the decoded value implements Measurable, Measurements is filled and
// validated so every entry has a required name and unit.
func DecodeResult(manufacturer, product, version string, u Uplink) (*Result, error) {
	k := Key{normalize(manufacturer), normalize(product), normalize(version)}
	if !k.Valid() {
		return nil, fmt.Errorf("%w: manufacturer, product, and version are required", ErrInvalidKey)
	}
	d, ok := Get(k.Manufacturer, k.Product, k.Version)
	if !ok {
		return nil, &NotFoundError{Key: k}
	}
	data, err := d.Decode(u)
	if err != nil {
		return nil, err
	}
	res := &Result{
		Key:    k,
		DevEUI: u.DevEUI,
		Time:   u.Time,
		FPort:  u.FPort,
		Data:   data,
	}
	if data == nil {
		return res, nil
	}
	if m, ok := data.(Measurable); ok {
		ms := m.Measurements()
		if err := MeasurementList(ms).Validate(); err != nil {
			return nil, fmt.Errorf("decoders: %s: %w", k, err)
		}
		res.Measurements = ms
	}
	return res, nil
}

// List returns all registered keys, sorted.
func List() []Key {
	mu.RLock()
	defer mu.RUnlock()
	keys := make([]Key, 0, len(registry))
	for k := range registry {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
	return keys
}
