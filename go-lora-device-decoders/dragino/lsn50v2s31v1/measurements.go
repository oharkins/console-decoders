package lsn50v2s31v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("battery_voltage", d.BatV, "V")
	l.AddPtr("temperature_1", d.TempC1, "C")
	l.AddPtr("adc_ch0_voltage", d.ADCCH0V, "V")
	l.AddPtr("adc_ch1_voltage", d.ADCCH1V, "V")
	l.AddPtr("adc_ch4_voltage", d.ADCCH4V, "V")
	l.AddPtr("temperature", d.TempCSHT, "C")
	l.AddPtr("humidity", d.HumSHT, "%")
	l.AddIntPtr("illuminance", d.Illum, "lx")
	l.AddPtr("distance", d.DistanceCM, "cm")
	l.AddPtr("distance_signal_strength", d.DistanceSignal, "1")
	l.AddPtr("temperature_2", d.TempC2, "C")
	l.AddPtr("temperature_3", d.TempC3, "C")
	l.AddIntPtr("weight", d.Weight, "g")
	l.AddIntPtr("count", d.Count, "count")
	return l
}
