package lht65npirv1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.AddPtr("battery_voltage", d.BatV, "V")
	l.AddPtr("temperature", d.TempCSHT, "C")
	l.AddPtr("humidity", d.HumSHT, "%")
	l.AddPtr("temperature_ds18b20", d.TempCDS, "C")
	l.AddPtr("temperature_tmp117", d.TempCTMP117, "C")
	l.AddInt64Ptr("exit_count", d.ExitCount, "count")
	l.AddIntPtr("exit_duration", d.ExitDuration, "s")
	l.AddIntPtr("move_count", d.MoveCount, "count")
	l.AddIntPtr("illuminance", d.ILLLx, "lx")
	l.AddPtr("adc_voltage", d.ADCV, "V")
	l.AddInt64Ptr("sys_timestamp", d.SysTimestamp, "s")
	l.AddPtr("external_temperature", d.ExtTempCSHT, "C")
	l.AddPtr("external_humidity", d.ExtHumSHT, "%")
	return l
}
