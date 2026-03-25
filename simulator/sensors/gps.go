package sensors

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/sensor-fusion/shared/types"
)

const (
	gpsBaseLat = 34.0522
	gpsBaseLon = -118.2437
)

// GenerateGPS returns a synthetic GPS SensorEvent near Los Angeles with a
// small random walk applied to the base position.
func GenerateGPS() types.SensorEvent {
	lat := gpsBaseLat + (rand.Float64()*2-1)*0.001
	lon := gpsBaseLon + (rand.Float64()*2-1)*0.001
	altitude := rand.Float64() * 10000
	confidence := 0.85 + rand.Float64()*0.14
	id := fmt.Sprintf("gps-%06x", rand.IntN(1<<24))

	return types.SensorEvent{
		ID:         id,
		Type:       types.GPS,
		Timestamp:  time.Now(),
		Lat:        lat,
		Lon:        lon,
		Altitude:   altitude,
		Confidence: confidence,
	}
}
