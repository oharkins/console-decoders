package lsph01v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("battery_voltage", d.BatV, "V")
	l.Add("temperature_ds18b20", d.TempCDS18B20, "C")
	l.Add("soil_ph", d.PH1Soil, "1")
	l.Add("soil_temperature", d.TempSoil, "C")
	l.AddInt("interrupt_flag", int(d.InterruptFlag), "1")
	l.AddInt("message_type", int(d.MessageType), "1")
	return l
}
