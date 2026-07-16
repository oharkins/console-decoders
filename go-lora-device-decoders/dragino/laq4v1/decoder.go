// Package laq4v1 decodes Dragino LAQ4 v1 uplinks.
package laq4v1

import (
	"fmt"

	decoders "github.com/oharkins/go-lora-device-decoders"
	"github.com/oharkins/go-lora-device-decoders/internal/num"
)

func init() {
	decoders.Register("dragino", "laq4", "v1", decoders.DecoderFunc(Decode))
}

type Data struct {
	BatV       float64  `json:"bat_v"`
	WorkMode   string   `json:"work_mode"`
	Alarm      *bool    `json:"alarm_status,omitempty"`
	TVOCPPB    *int     `json:"tvoc_ppb,omitempty"`
	CO2PPM     *int     `json:"co2_ppm,omitempty"`
	TempCSHT   *float64 `json:"temp_c_sht,omitempty"`
	HumSHT     *float64 `json:"hum_sht,omitempty"`
	SHTTempMin *int8    `json:"sht_temp_min,omitempty"`
	SHTTempMax *int8    `json:"sht_temp_max,omitempty"`
	SHTHumMin  *uint8   `json:"sht_hum_min,omitempty"`
	SHTHumMax  *uint8   `json:"sht_hum_max,omitempty"`
	CO2Min     *int     `json:"co2_min,omitempty"`
	CO2Max     *int     `json:"co2_max,omitempty"`
}

func Decode(u decoders.Uplink) (any, error) {
	b := u.Payload
	if len(b) != 11 {
		return nil, fmt.Errorf("laq4v1: want 11 bytes, got %d", len(b))
	}
	mode := (b[2] & 0x7C) >> 2
	d := &Data{
		BatV: float64(uint16(b[0])<<8|uint16(b[1])) / 1000,
	}
	switch mode {
	case 1:
		d.WorkMode = "CO2"
		alarm := b[2]&0x01 != 0
		tvoc := int(uint16(b[3])<<8 | uint16(b[4]))
		co2 := int(uint16(b[5])<<8 | uint16(b[6]))
		temp := num.Round(float64(int16(uint16(b[7])<<8|uint16(b[8])))/10, 2)
		hum := num.Round(float64(uint16(b[9])<<8|uint16(b[10]))/10, 1)
		d.Alarm = num.Ptr(alarm)
		d.TVOCPPB = num.Ptr(tvoc)
		d.CO2PPM = num.Ptr(co2)
		d.TempCSHT = num.Ptr(temp)
		d.HumSHT = num.Ptr(hum)
	case 31:
		d.WorkMode = "ALARM"
		d.SHTTempMin = num.Ptr(int8(b[3]))
		d.SHTTempMax = num.Ptr(int8(b[4]))
		d.SHTHumMin = num.Ptr(b[5])
		d.SHTHumMax = num.Ptr(b[6])
		d.CO2Min = num.Ptr(int(uint16(b[7])<<8 | uint16(b[8])))
		d.CO2Max = num.Ptr(int(uint16(b[9])<<8 | uint16(b[10])))
	}
	return d, nil
}
