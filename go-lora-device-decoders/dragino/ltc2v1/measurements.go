package ltc2v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("battery_voltage", d.BatV, "V")
	l.AddPtr("temperature_channel1", d.TempChannel1, "C")
	l.AddPtr("temperature_channel2", d.TempChannel2, "C")
	l.AddPtr("res_channel1", d.ResChannel1, "ohm")
	l.AddPtr("res_channel2", d.ResChannel2, "ohm")
	l.Add("sys_timestamp", float64(d.SysTimestamp), "s")
	return l
}
