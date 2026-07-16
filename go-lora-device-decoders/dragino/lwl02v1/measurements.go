package lwl02v1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.Add("battery_voltage", d.BatV, "V")
	l.AddInt("mod", int(d.Mod), "1")
	l.AddIntPtr("door_open_status", d.DoorOpenStatus, "1")
	l.AddIntPtr("water_leak_status", d.WaterLeakStatus, "1")
	l.AddIntPtr("door_open_times", d.DoorOpenTimes, "count")
	l.AddIntPtr("last_door_open_duration", d.LastDoorOpenDuration, "s")
	l.AddIntPtr("water_leak_times", d.WaterLeakTimes, "count")
	l.AddIntPtr("last_water_leak_duration", d.LastWaterLeakDuration, "s")
	l.AddIntPtr("alarm", d.Alarm, "1")
	return l
}
