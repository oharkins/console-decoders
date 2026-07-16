// Package lht65v1 decodes Dragino LHT65 v1 uplinks.
// Registers as dragino/lht65/v1.
package lht65v1

import (
	"fmt"

	decoders "github.com/oharkins/go-lora-device-decoders"
	"github.com/oharkins/go-lora-device-decoders/internal/num"
)

func init() {
	decoders.Register("dragino", "lht65", "v1", decoders.DecoderFunc(Decode))
}

var sensorTypes = map[byte]string{
	0: "No external sensor",
	1: "Temperature Sensor",
	4: "Interrupt/Door Sensor send",
	5: "Illumination Sensor",
	6: "ADC Sensor",
	7: "Interrupt Sensor count",
}

var batLevels = [4]string{"Ultra Low", "Low", "OK", "Good"}

// Data is the decoded LHT65 uplink.
type Data struct {
	BatLevel               string   `json:"bat_level"`
	SensorType             string   `json:"sensor_type"`
	BatteryVoltage         float64  `json:"battery_voltage"`
	Temperature            float64  `json:"temperature"`
	Humidity               float64  `json:"humidity"`
	ExternalTemperature    *float64 `json:"external_temperature,omitempty"`
	InterruptPinLevel      *string  `json:"interrupt_pin_level,omitempty"`
	InterruptStatus        *string  `json:"interrupt_status,omitempty"`
	Illumination           *int     `json:"illumination,omitempty"`
	ADCVoltage             *float64 `json:"adc_voltage,omitempty"`
	InterruptCount         *int     `json:"interrupt_count,omitempty"`
	SensorConnectionStatus *string  `json:"sensor_connection_status,omitempty"`
}

// Decode decodes an LHT65 v1 uplink payload.
func Decode(u decoders.Uplink) (any, error) {
	b := u.Payload
	if len(b) < 9 {
		return nil, fmt.Errorf("lht65v1: payload too short: %d bytes (want >= 9)", len(b))
	}

	sensorType := b[6] & 0x7F

	name, ok := sensorTypes[sensorType]
	if !ok {
		name = "Unknown sensor type"
	}

	batteryRaw := uint16(b[0])<<8 | uint16(b[1])
	d := &Data{
		BatLevel:       batLevels[batteryRaw>>14],
		SensorType:     name,
		BatteryVoltage: float64(batteryRaw&0x3FFF) / 1000,
		Temperature:    num.Round(float64(int16(uint16(b[2])<<8|uint16(b[3])))/100, 2),
		Humidity:       num.Round(float64(uint16(b[4])<<8|uint16(b[5]))/10, 1),
	}

	raw := uint16(b[7])<<8 | uint16(b[8])

	switch sensorType {
	case 1:
		d.ExternalTemperature = num.Ptr(num.Round(float64(int16(raw))/100, 2))
	case 4:
		lvl := "Low"
		if b[7] != 0 {
			lvl = "High"
		}
		st := "False"
		if b[8] != 0 {
			st = "True"
		}
		d.InterruptPinLevel = num.Ptr(lvl)
		d.InterruptStatus = num.Ptr(st)
	case 5:
		d.Illumination = num.Ptr(int(raw))
	case 6:
		d.ADCVoltage = num.Ptr(float64(raw) / 1000)
	case 7:
		d.InterruptCount = num.Ptr(int(raw))
	}

	if b[6]&0x80 != 0 {
		d.SensorConnectionStatus = num.Ptr("Sensor no connection")
	}

	return d, nil
}
