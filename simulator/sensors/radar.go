package sensors

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/sensor-fusion/shared/types"
)

const (
	radarBaseLat = 34.0522
	radarBaseLon = -118.2437
)

type radarPayload struct {
	RangeKm    float64 `json:"range_km"`
	BearingDeg float64 `json:"bearing_deg"`
	RCS        float64 `json:"rcs"`
}

// GenerateRadar returns a synthetic Radar SensorEvent near Los Angeles.
func GenerateRadar() types.SensorEvent {
	lat := radarBaseLat + (rand.Float64()*2-1)*0.005
	lon := radarBaseLon + (rand.Float64()*2-1)*0.005
	altitude := 500 + rand.Float64()*(15000-500)
	confidence := 0.70 + rand.Float64()*0.25
	id := fmt.Sprintf("rdr-%06x", rand.IntN(1<<24))

	p := radarPayload{
		RangeKm:    5 + rand.Float64()*(200-5),
		BearingDeg: rand.Float64() * 360,
		RCS:        0.1 + rand.Float64()*(100-0.1),
	}
	payload, _ := json.Marshal(p)

	return types.SensorEvent{
		ID:         id,
		Type:       types.Radar,
		Timestamp:  time.Now(),
		Lat:        lat,
		Lon:        lon,
		Altitude:   altitude,
		Confidence: confidence,
		Payload:    payload,
	}
}
