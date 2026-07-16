package lbt1v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.AddInt("step_count", int(d.StepCount), "count")
	l.AddInt("alarm", int(d.Alarm), "1")
	l.Add("battery_voltage", d.BatV, "V")
	return l
}
