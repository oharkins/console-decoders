package lht65nvibv1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("battery_voltage", d.BatV, "V")
	l.AddInt("mod", int(d.Mod), "1")
	l.AddUint32Ptr("vib_count", d.VibCount, "count")
	l.AddUint32Ptr("work_min", d.WorkMin, "s")
	l.AddPtr("temperature", d.TempCSHT, "C")
	l.AddPtr("humidity", d.HumSHT, "%")
	return l
}
