package lht65v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("battery_voltage", d.BatteryVoltage, "V")
	l.Add("temperature", d.Temperature, "C")
	l.Add("humidity", d.Humidity, "%")
	l.AddPtr("external_temperature", d.ExternalTemperature, "C")
	l.AddIntPtr("illuminance", d.Illumination, "lx")
	l.AddPtr("adc_voltage", d.ADCVoltage, "V")
	l.AddIntPtr("interrupt_count", d.InterruptCount, "count")
	return l
}
