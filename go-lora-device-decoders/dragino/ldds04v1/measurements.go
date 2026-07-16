package ldds04v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("battery_voltage", d.BatV, "V")
	l.Add("distance_1", d.Distance1CM, "cm")
	l.Add("distance_2", d.Distance2CM, "cm")
	l.Add("distance_3", d.Distance3CM, "cm")
	l.Add("distance_4", d.Distance4CM, "cm")
	l.AddInt("mes_type", int(d.MesType), "1")
	return l
}
