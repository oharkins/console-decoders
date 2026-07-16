// Package lwl02v1 decodes Dragino LWL02 v1 uplinks.
package lwl02v1

import (
	"fmt"

	decoders "github.com/oharkins/go-lora-device-decoders"
	"github.com/oharkins/go-lora-device-decoders/internal/num"
)

func init() {
	decoders.Register("dragino", "lwl02", "v1", decoders.DecoderFunc(Decode))
}

type Data struct {
	BatV                  float64 `json:"bat_v"`
	Mod                   int     `json:"mod"`
	DoorOpenStatus        *int    `json:"door_open_status,omitempty"`
	WaterLeakStatus       *int    `json:"water_leak_status,omitempty"`
	DoorOpenTimes         *int    `json:"door_open_times,omitempty"`
	LastDoorOpenDuration  *int    `json:"last_door_open_duration,omitempty"`
	WaterLeakTimes        *int    `json:"water_leak_times,omitempty"`
	LastWaterLeakDuration *int    `json:"last_water_leak_duration,omitempty"`
	Alarm                 *int    `json:"alarm,omitempty"`
}

func Decode(u decoders.Uplink) (any, error) {
	b := u.Payload
	if len(b) < 10 {
		return nil, fmt.Errorf("lwl02v1: payload too short: %d bytes (want >= 10)", len(b))
	}
	bat := float64((uint16(b[0])<<8|uint16(b[1]))&0x3FFF) / 1000
	doorStatus := int((b[0] & 0x80) >> 7)
	waterStatus := int((b[0] & 0x40) >> 6)
	mod := int(b[2])
	alarm := int(b[9] & 0x01)
	d := &Data{BatV: bat, Mod: mod}
	switch mod {
	case 1:
		openTimes := int(uint32(b[3])<<16 | uint32(b[4])<<8 | uint32(b[5]))
		openDur := int(uint32(b[6])<<16 | uint32(b[7])<<8 | uint32(b[8]))
		d.DoorOpenStatus = num.Ptr(doorStatus)
		d.DoorOpenTimes = num.Ptr(openTimes)
		d.LastDoorOpenDuration = num.Ptr(openDur)
		d.Alarm = num.Ptr(alarm)
	case 2:
		leakTimes := int(uint32(b[3])<<16 | uint32(b[4])<<8 | uint32(b[5]))
		leakDur := int(uint32(b[6])<<16 | uint32(b[7])<<8 | uint32(b[8]))
		d.WaterLeakStatus = num.Ptr(waterStatus)
		d.WaterLeakTimes = num.Ptr(leakTimes)
		d.LastWaterLeakDuration = num.Ptr(leakDur)
	case 3:
		d.DoorOpenStatus = num.Ptr(doorStatus)
		d.WaterLeakStatus = num.Ptr(waterStatus)
		d.Alarm = num.Ptr(alarm)
	}
	return d, nil
}
