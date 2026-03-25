package sensors

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/sensor-fusion/shared/types"
)

const (
	thermalBaseLat = 34.0522
	thermalBaseLon = -118.2437
)

type thermalPayload struct {
	TemperatureC    float64 `json:"temperature_c"`
	HeatSignatureM2 float64 `json:"heat_signature_m2"`
}

// GenerateThermal returns a synthetic Thermal SensorEvent near Los Angeles.
func GenerateThermal() types.SensorEvent {
	lat := thermalBaseLat + (rand.Float64()*2-1)*0.001
	lon := thermalBaseLon + (rand.Float64()*2-1)*0.001
	confidence := 0.75 + rand.Float64()*0.20
	id := fmt.Sprintf("thm-%06x", rand.IntN(1<<24))

	p := thermalPayload{
		TemperatureC:    15 + rand.Float64()*(45-15),
		HeatSignatureM2: 0.5 + rand.Float64()*(50-0.5),
	}
	payload, _ := json.Marshal(p)

	return types.SensorEvent{
		ID:         id,
		Type:       types.Thermal,
		Timestamp:  time.Now(),
		Lat:        lat,
		Lon:        lon,
		Altitude:   0,
		Confidence: confidence,
		Payload:    payload,
	}
}
