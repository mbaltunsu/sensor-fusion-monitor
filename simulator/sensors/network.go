package sensors

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/sensor-fusion/shared/types"
)

// networkNodes are fixed sensor node positions in the LA area.
var networkNodes = [][2]float64{
	{34.0522, -118.2437},
	{34.0195, -118.4912},
	{34.1478, -118.1445},
	{33.9425, -118.4081},
}

type networkPayload struct {
	PacketLossPct float64 `json:"packet_loss_pct"`
	LatencyMs     float64 `json:"latency_ms"`
	SignalDbm     float64 `json:"signal_dbm"`
}

// GenerateNetwork returns a synthetic Network SensorEvent from one of the
// predefined fixed node positions near Los Angeles.
func GenerateNetwork() types.SensorEvent {
	node := networkNodes[rand.IntN(len(networkNodes))]
	lat := node[0] + (rand.Float64()*2-1)*0.0005
	lon := node[1] + (rand.Float64()*2-1)*0.0005
	confidence := 0.60 + rand.Float64()*0.35
	id := fmt.Sprintf("net-%06x", rand.IntN(1<<24))

	p := networkPayload{
		PacketLossPct: rand.Float64() * 5,
		LatencyMs:     1 + rand.Float64()*(200-1),
		SignalDbm:     -90 + rand.Float64()*60,
	}
	payload, _ := json.Marshal(p)

	return types.SensorEvent{
		ID:         id,
		Type:       types.Network,
		Timestamp:  time.Now(),
		Lat:        lat,
		Lon:        lon,
		Altitude:   0,
		Confidence: confidence,
		Payload:    payload,
	}
}
