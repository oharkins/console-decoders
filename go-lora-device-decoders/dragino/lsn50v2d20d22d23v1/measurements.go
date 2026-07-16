package lsn50v2d20d22d23v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.AddPtr("battery_voltage", d.BatV, "V")
	if d.AlarmStatus != nil {
		v := 0.0
		if *d.AlarmStatus {
			v = 1
		}
		l.Add("alarm", v, "1")
	}
	addAnyTemp := func(name string, v any) {
		switch t := v.(type) {
		case float64:
			l.Add(name, t, "C")
		case *float64:
			l.AddPtr(name, t, "C")
		case int:
			l.Add(name, float64(t), "C")
		}
	}
	addAnyTemp("temperature_red", d.TempRed)
	addAnyTemp("temperature_white", d.TempWhite)
	addAnyTemp("temperature_black", d.TempBlack)
	return l
}
