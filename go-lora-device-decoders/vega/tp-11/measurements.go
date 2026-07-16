package tp11

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.AddInt("battery_percentage", int(d.BatteryPercentage), "%")
	l.Add("current", d.MA, "mA")
	l.Add("current_low", d.MALow, "mA")
	l.Add("current_high", d.MAHigh, "mA")
	l.AddInt("temperature", int(d.Temperature), "C")
	if d.Value != nil && d.Unit != "" {
		l.Add("value", *d.Value, d.Unit)
	}
	if d.ValueLow != nil && d.Unit != "" {
		l.Add("value_low", *d.ValueLow, d.Unit)
	}
	if d.ValueHigh != nil && d.Unit != "" {
		l.Add("value_high", *d.ValueHigh, d.Unit)
	}
	return l
}
