package sensors

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/sensor-fusion/shared/types"
)

const (
	droneBaseLat = 34.0522
	droneBaseLon = -118.2437
)

type dronePayload struct {
	HeadingDeg float64 `json:"heading_deg"`
	SpeedMps   float64 `json:"speed_mps"`
	BatteryPct float64 `json:"battery_pct"`
}

// GenerateDrone returns a synthetic Drone SensorEvent near Los Angeles with
// a tight random walk and low-altitude flight characteristics.
func GenerateDrone() types.SensorEvent {
	lat := droneBaseLat + (rand.Float64()*2-1)*0.0005
	lon := droneBaseLon + (rand.Float64()*2-1)*0.0005
	altitude := 50 + rand.Float64()*(500-50)
	confidence := 0.80 + rand.Float64()*0.18
	id := fmt.Sprintf("drn-%06x", rand.IntN(1<<24))

	p := dronePayload{
		HeadingDeg: rand.Float64() * 360,
		SpeedMps:   rand.Float64() * 30,
		BatteryPct: 10 + rand.Float64()*(100-10),
	}
	payload, _ := json.Marshal(p)

	return types.SensorEvent{
		ID:         id,
		Type:       types.Drone,
		Timestamp:  time.Now(),
		Lat:        lat,
		Lon:        lon,
		Altitude:   altitude,
		Confidence: confidence,
		Payload:    payload,
	}
}
