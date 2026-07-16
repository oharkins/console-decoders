package decoders

import "fmt"

// Measurement is one numeric reading for time-series ingestion
// (Timestream, InfluxDB, etc.). Name, Value, and Unit are always required.
//
// Name uses snake_case and should be stable across device models when the
// physical quantity is the same (e.g. "battery_voltage", "temperature").
// Unit is a short engineering unit string such as "V", "C", "%", "mm", "mA".
type Measurement struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

// Validate reports whether all required fields are present.
func (m Measurement) Validate() error {
	if m.Name == "" {
		return fmt.Errorf("measurement: name is required")
	}
	if m.Unit == "" {
		return fmt.Errorf("measurement %q: unit is required", m.Name)
	}
	return nil
}

// Measurable is implemented by decoder Data types that expose a flat list of
// measurements for a sensor pipeline. Device-specific labels and enums stay on
// the concrete Data type; Measurements() carries only numeric readings.
type Measurable interface {
	Measurements() []Measurement
}

// MeasurementList is a convenience builder for Measurements() implementations.
type MeasurementList []Measurement

// Add appends a required measurement.
func (l *MeasurementList) Add(name string, value float64, unit string) {
	*l = append(*l, Measurement{Name: name, Value: value, Unit: unit})
}

// AddPtr appends a measurement when value is non-nil.
func (l *MeasurementList) AddPtr(name string, value *float64, unit string) {
	if value != nil {
		l.Add(name, *value, unit)
	}
}

// AddInt appends an integer measurement as float64.
func (l *MeasurementList) AddInt(name string, value int, unit string) {
	l.Add(name, float64(value), unit)
}

// AddIntPtr appends when value is non-nil.
func (l *MeasurementList) AddIntPtr(name string, value *int, unit string) {
	if value != nil {
		l.Add(name, float64(*value), unit)
	}
}

// AddInt64Ptr appends when value is non-nil.
func (l *MeasurementList) AddInt64Ptr(name string, value *int64, unit string) {
	if value != nil {
		l.Add(name, float64(*value), unit)
	}
}

// AddUint32Ptr appends when value is non-nil.
func (l *MeasurementList) AddUint32Ptr(name string, value *uint32, unit string) {
	if value != nil {
		l.Add(name, float64(*value), unit)
	}
}

// Validate checks every measurement in the list.
func (l MeasurementList) Validate() error {
	for i, m := range l {
		if err := m.Validate(); err != nil {
			return fmt.Errorf("measurements[%d]: %w", i, err)
		}
	}
	return nil
}
