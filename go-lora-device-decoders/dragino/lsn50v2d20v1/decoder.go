// Package lsn50v2d20v1 decodes Dragino LSN50v2-D20 v1 uplinks.
package lsn50v2d20v1

import (
	"fmt"

	decoders "github.com/oharkins/go-lora-device-decoders"
	"github.com/oharkins/go-lora-device-decoders/internal/num"
)

func init() {
	decoders.Register("dragino", "lsn50v2-d20", "v1", decoders.DecoderFunc(Decode))
}

type Data struct {
	WorkMode       string   `json:"work_mode,omitempty"`
	BatV           float64  `json:"bat_v"`
	TempC1         *float64 `json:"temp_c1,omitempty"`
	ADCCH0V        *float64 `json:"adc_ch0v,omitempty"`
	ADCCH1V        *float64 `json:"adc_ch1v,omitempty"`
	ADCCH4V        *float64 `json:"adc_ch4v,omitempty"`
	DigitalIStatus string   `json:"digital_i_status,omitempty"`
	EXTITrigger    string   `json:"exti_trigger,omitempty"`
	DoorStatus     string   `json:"door_status,omitempty"`
	TempCSHT       *float64 `json:"temp_c_sht,omitempty"`
	HumSHT         *float64 `json:"hum_sht,omitempty"`
	Illum          *int     `json:"illum,omitempty"`
	DistanceCM     *float64 `json:"distance_cm,omitempty"`
	DistanceSignal *float64 `json:"distance_signal_strength,omitempty"`
	TempC2         *float64 `json:"temp_c2,omitempty"`
	TempC3         *float64 `json:"temp_c3,omitempty"`
	Weight         *int     `json:"weight,omitempty"`
	Count          *int     `json:"count,omitempty"`
	TempC1Min      *int8    `json:"temp_c1_min,omitempty"`
	TempC1Max      *int8    `json:"temp_c1_max,omitempty"`
	SHTEmpMin      *int8    `json:"sht_temp_min,omitempty"`
	SHTEmpMax      *int8    `json:"sht_temp_max,omitempty"`
	SHTHumMin      *uint8   `json:"sht_hum_min,omitempty"`
	SHTHumMax      *uint8   `json:"sht_hum_max,omitempty"`
}

func signed16(hi, lo byte) float64 {
	return float64(int16(uint16(hi)<<8 | uint16(lo)))
}

func Decode(u decoders.Uplink) (any, error) {
	b := u.Payload
	if len(b) < 11 {
		return nil, fmt.Errorf("lsn50v2d20v1: payload too short: %d bytes", len(b))
	}
	mode := (b[6] & 0x7C) >> 2
	d := &Data{}

	if mode != 2 && mode != 31 {
		d.BatV = float64(uint16(b[0])<<8|uint16(b[1])) / 1000
		d.TempC1 = num.Ptr(num.Round(signed16(b[2], b[3])/10, 2))
		d.ADCCH0V = num.Ptr(float64(uint16(b[4])<<8|uint16(b[5])) / 1000)
		if b[6]&0x02 != 0 {
			d.DigitalIStatus = "H"
		} else {
			d.DigitalIStatus = "L"
		}
		if mode != 6 {
			if b[6]&0x01 != 0 {
				d.EXTITrigger = "TRUE"
			} else {
				d.EXTITrigger = "FALSE"
			}
			if b[6]&0x80 != 0 {
				d.DoorStatus = "CLOSE"
			} else {
				d.DoorStatus = "OPEN"
			}
		}
	}

	switch mode {
	case 0:
		d.WorkMode = "IIC"
		iic9 := uint16(b[9])<<8 | uint16(b[10])
		if iic9 == 0 {
			v := int(int16(uint16(b[7])<<8 | uint16(b[8])))
			d.Illum = num.Ptr(v)
		} else {
			d.TempCSHT = num.Ptr(num.Round(signed16(b[7], b[8])/10, 2))
			d.HumSHT = num.Ptr(num.Round(float64(uint16(b[9])<<8|uint16(b[10]))/10, 1))
		}
	case 1:
		d.WorkMode = "Distance"
		d.DistanceCM = num.Ptr(num.Round(float64(uint16(b[7])<<8|uint16(b[8]))/10, 1))
		sig := uint16(b[9])<<8 | uint16(b[10])
		if sig != 0xFFFF {
			s := num.Round(float64(sig), 0)
			d.DistanceSignal = num.Ptr(s)
		}
	case 2:
		d.WorkMode = "3ADC"
		d.BatV = float64(b[11]) / 10
		d.ADCCH0V = num.Ptr(float64(uint16(b[0])<<8|uint16(b[1])) / 1000)
		d.ADCCH1V = num.Ptr(float64(uint16(b[2])<<8|uint16(b[3])) / 1000)
		d.ADCCH4V = num.Ptr(float64(uint16(b[4])<<8|uint16(b[5])) / 1000)
		if b[6]&0x02 != 0 {
			d.DigitalIStatus = "H"
		} else {
			d.DigitalIStatus = "L"
		}
		if b[6]&0x01 != 0 {
			d.EXTITrigger = "TRUE"
		} else {
			d.EXTITrigger = "FALSE"
		}
		if b[6]&0x80 != 0 {
			d.DoorStatus = "CLOSE"
		} else {
			d.DoorStatus = "OPEN"
		}
		iic9 := uint16(b[9])<<8 | uint16(b[10])
		if iic9 == 0 {
			v := int(int16(uint16(b[7])<<8 | uint16(b[8])))
			d.Illum = num.Ptr(v)
		} else {
			d.TempCSHT = num.Ptr(num.Round(signed16(b[7], b[8])/10, 2))
			d.HumSHT = num.Ptr(num.Round(float64(uint16(b[9])<<8|uint16(b[10]))/10, 1))
		}
	case 3:
		d.WorkMode = "3DS18B20"
		d.TempC2 = num.Ptr(num.Round(signed16(b[7], b[8])/10, 2))
		d.TempC3 = num.Ptr(num.Round(signed16(b[9], b[10])/10, 1))
	case 4:
		d.WorkMode = "Weight"
		w := int(int16(uint16(b[7])<<8 | uint16(b[8])))
		d.Weight = num.Ptr(w)
	case 5:
		d.WorkMode = "Count"
		c := int(uint32(b[7])<<24 | uint32(b[8])<<16 | uint32(b[9])<<8 | uint32(b[10]))
		d.Count = num.Ptr(c)
	case 31:
		d.WorkMode = "ALARM"
		d.BatV = float64(uint16(b[0])<<8|uint16(b[1])) / 1000
		d.TempC1 = num.Ptr(num.Round(signed16(b[2], b[3])/10, 2))
		d.TempC1Min = num.Ptr(int8(b[4]))
		d.TempC1Max = num.Ptr(int8(b[5]))
		d.SHTEmpMin = num.Ptr(int8(b[7]))
		d.SHTEmpMax = num.Ptr(int8(b[8]))
		d.SHTHumMin = num.Ptr(b[9])
		d.SHTHumMax = num.Ptr(b[10])
	}
	return d, nil
}
