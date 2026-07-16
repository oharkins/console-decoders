package llds12v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("battery_voltage", d.BatV, "V")
	l.Add("temperature_ds18b20", d.TempCDS18B20, "C")
	l.Add("lidar_distance", d.LidarDistanceCM, "cm")
	l.AddInt("lidar_signal_strength", int(d.LidarSignalStrength), "1")
	l.AddInt("lidar_temperature", int(d.LidarTemp), "C")
	l.AddInt("interrupt_flag", int(d.InterruptFlag), "1")
	l.AddInt("message_type", int(d.MessageType), "1")
	return l
}
