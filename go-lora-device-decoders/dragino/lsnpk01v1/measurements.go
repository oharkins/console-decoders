package lsnpk01v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("battery_voltage", d.BatV, "V")
	l.Add("temperature_ds18b20", d.TempCDS18B20, "C")
	l.AddInt("soil_nitrogen", int(d.NSoil), "mg/kg")
	l.AddInt("soil_phosphorus", int(d.PSoil), "mg/kg")
	l.AddInt("soil_potassium", int(d.KSoil), "mg/kg")
	l.AddInt("interrupt_flag", int(d.InterruptFlag), "1")
	l.AddInt("message_type", int(d.MessageType), "1")
	return l
}
