package lgt92v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("latitude", d.Latitude, "deg")
	l.Add("longitude", d.Longitude, "deg")
	l.Add("altitude", d.Altitude, "m")
	l.AddInt("accuracy", int(d.Accuracy), "m")
	l.Add("roll", d.Roll, "deg")
	l.Add("pitch", d.Pitch, "deg")
	l.Add("battery_voltage", d.BatV, "V")
	l.Add("hdop", d.HDOP, "1")
	return l
}
