package lt22222lv1

import (
	decoders "github.com/oharkins/go-lora-device-decoders"
)

// Measurements returns required name/value/unit readings for a sensor pipeline.
func (d *Data) Measurements() []decoders.Measurement {
	var l decoders.MeasurementList
	l.AddIntPtr("count1_times", d.Count1Times, "count")
	l.AddIntPtr("count2_times", d.Count2Times, "count")
	l.AddIntPtr("acount_times", d.AcountTimes, "count")
	l.AddPtr("avi1_voltage", d.AVI1V, "V")
	l.AddPtr("avi2_voltage", d.AVI2V, "V")
	l.AddPtr("aci1_current", d.ACI1MA, "mA")
	l.AddPtr("aci2_current", d.ACI2MA, "mA")
	return l
}
