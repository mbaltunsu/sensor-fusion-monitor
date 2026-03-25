package scenarios

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"github.com/sensor-fusion/shared/types"
)

// radarStationLat/Lon is the fixed radar station used for range/bearing calculations.
const (
	radarStationLat = 34.052
	radarStationLon = -118.244
)

// networkNodes mirrors the four fixed nodes defined in sensors/network.go.
var scenarioNetworkNodes = [][2]float64{
	{34.0522, -118.2437},
	{34.0195, -118.4912},
	{34.1478, -118.1445},
	{33.9425, -118.4081},
}

const networkDetectionRangeM = 10_000.0 // 10 km

// --- GPS ---

type gpsScenarioPayload struct{}

func detectWithGPS(obj *SimObject, now time.Time) types.SensorEvent {
	lat := obj.CurrentLat + (rand.Float64()*2-1)*0.0001
	lon := obj.CurrentLon + (rand.Float64()*2-1)*0.0001
	confidence := 0.88 + rand.Float64()*0.08
	id := fmt.Sprintf("gps-%06x", rand.IntN(1<<24))

	return types.SensorEvent{
		ID:         id,
		ObjectID:   obj.ID,
		Type:       types.GPS,
		Timestamp:  now,
		Lat:        lat,
		Lon:        lon,
		Altitude:   obj.CurrentAlt,
		Confidence: confidence,
	}
}

// --- Radar ---

type radarScenarioPayload struct {
	RangeKm    float64 `json:"range_km"`
	BearingDeg float64 `json:"bearing_deg"`
	RCS        float64 `json:"rcs"`
}

func detectWithRadar(obj *SimObject, now time.Time) types.SensorEvent {
	lat := obj.CurrentLat + (rand.Float64()*2-1)*0.0003
	lon := obj.CurrentLon + (rand.Float64()*2-1)*0.0003
	alt := obj.CurrentAlt + (rand.Float64()*2-1)*50
	confidence := 0.72 + rand.Float64()*0.18
	id := fmt.Sprintf("rdr-%06x", rand.IntN(1<<24))

	distM := haversineDistance(radarStationLat, radarStationLon, obj.CurrentLat, obj.CurrentLon)
	bearing := bearingTo(radarStationLat, radarStationLon, obj.CurrentLat, obj.CurrentLon)
	rcs := rcsForType(obj.ObjType)

	p := radarScenarioPayload{
		RangeKm:    distM / 1000,
		BearingDeg: bearing,
		RCS:        rcs,
	}
	payload, _ := json.Marshal(p)

	return types.SensorEvent{
		ID:         id,
		ObjectID:   obj.ID,
		Type:       types.Radar,
		Timestamp:  now,
		Lat:        lat,
		Lon:        lon,
		Altitude:   alt,
		Confidence: confidence,
		Payload:    payload,
	}
}

func rcsForType(objType string) float64 {
	switch objType {
	case "aircraft":
		return 15 + rand.Float64()*(30-15)
	case "drone":
		return 0.1 + rand.Float64()*(1.0-0.1)
	default: // vehicle
		return 5 + rand.Float64()*(10-5)
	}
}

// --- Drone sensor ---

type droneScenarioPayload struct {
	HeadingDeg float64 `json:"heading_deg"`
	SpeedMps   float64 `json:"speed_mps"`
	BatteryPct float64 `json:"battery_pct"`
}

func detectWithDroneSensor(obj *SimObject, now time.Time, tickCount int) types.SensorEvent {
	lat := obj.CurrentLat + (rand.Float64()*2-1)*0.0001
	lon := obj.CurrentLon + (rand.Float64()*2-1)*0.0001
	id := fmt.Sprintf("drn-%06x", rand.IntN(1<<24))

	// Drone sensor only detects objects below 1000m altitude.
	if obj.CurrentAlt >= 1000 {
		// Return a zero event with no ObjectID so the caller can filter if
		// desired; the manager will still append it, but confidence=0 signals
		// no-detection to downstream consumers.
		return types.SensorEvent{
			ID:        id,
			ObjectID:  obj.ID,
			Type:      types.Drone,
			Timestamp: now,
			Lat:       lat,
			Lon:       lon,
			Altitude:  obj.CurrentAlt,
		}
	}

	// Confidence escalates over time.
	var confidence float64
	switch {
	case tickCount >= 40:
		confidence = 0.70 + rand.Float64()*0.15
	case tickCount >= 20:
		confidence = 0.55 + rand.Float64()*0.15
	default:
		confidence = 0.35 + rand.Float64()*0.15
	}

	p := droneScenarioPayload{
		HeadingDeg: obj.Heading,
		SpeedMps:   obj.SpeedMps,
		BatteryPct: 10 + rand.Float64()*90,
	}
	payload, _ := json.Marshal(p)

	return types.SensorEvent{
		ID:         id,
		ObjectID:   obj.ID,
		Type:       types.Drone,
		Timestamp:  now,
		Lat:        lat,
		Lon:        lon,
		Altitude:   obj.CurrentAlt,
		Confidence: confidence,
		Payload:    payload,
	}
}

// --- Thermal ---

type thermalScenarioPayload struct {
	TemperatureC    float64 `json:"temperature_c"`
	HeatSignatureM2 float64 `json:"heat_signature_m2"`
}

func detectWithThermal(obj *SimObject, now time.Time) types.SensorEvent {
	lat := obj.CurrentLat + (rand.Float64()*2-1)*0.0002
	lon := obj.CurrentLon + (rand.Float64()*2-1)*0.0002
	confidence := 0.75 + rand.Float64()*0.15
	id := fmt.Sprintf("thm-%06x", rand.IntN(1<<24))

	p := thermalScenarioPayload{
		TemperatureC:    150 + rand.Float64()*200,
		HeatSignatureM2: heatSigForType(obj.ObjType),
	}
	payload, _ := json.Marshal(p)

	return types.SensorEvent{
		ID:         id,
		ObjectID:   obj.ID,
		Type:       types.Thermal,
		Timestamp:  now,
		Lat:        lat,
		Lon:        lon,
		Altitude:   0,
		Confidence: confidence,
		Payload:    payload,
	}
}

func heatSigForType(objType string) float64 {
	switch objType {
	case "aircraft":
		return 20 + rand.Float64()*(40-20)
	case "drone":
		return 0.5 + rand.Float64()*(2.0-0.5)
	default: // vehicle
		return 5 + rand.Float64()*(15-5)
	}
}

// --- Network ---

type networkScenarioPayload struct {
	PacketLossPct float64 `json:"packet_loss_pct"`
	LatencyMs     float64 `json:"latency_ms"`
	SignalDbm     float64 `json:"signal_dbm"`
}

func detectWithNetwork(obj *SimObject, now time.Time) types.SensorEvent {
	id := fmt.Sprintf("net-%06x", rand.IntN(1<<24))

	// Find nearest node within range.
	nearestNode, nearestDist := nearestNetworkNode(obj.CurrentLat, obj.CurrentLon)
	if nearestDist > networkDetectionRangeM {
		// Out of range — return zero-confidence event.
		return types.SensorEvent{
			ID:        id,
			ObjectID:  obj.ID,
			Type:      types.Network,
			Timestamp: now,
			Lat:       nearestNode[0],
			Lon:       nearestNode[1],
		}
	}

	confidence := 0.60 + rand.Float64()*0.25

	p := networkScenarioPayload{
		PacketLossPct: rand.Float64() * 5,
		LatencyMs:     1 + rand.Float64()*199,
		SignalDbm:     -90 + rand.Float64()*60,
	}
	payload, _ := json.Marshal(p)

	return types.SensorEvent{
		ID:         id,
		ObjectID:   obj.ID,
		Type:       types.Network,
		Timestamp:  now,
		Lat:        nearestNode[0],
		Lon:        nearestNode[1],
		Altitude:   0,
		Confidence: confidence,
		Payload:    payload,
	}
}

func nearestNetworkNode(lat, lon float64) ([2]float64, float64) {
	bestNode := scenarioNetworkNodes[0]
	bestDist := math.MaxFloat64
	for _, node := range scenarioNetworkNodes {
		d := haversineDistance(lat, lon, node[0], node[1])
		if d < bestDist {
			bestDist = d
			bestNode = node
		}
	}
	return bestNode, bestDist
}
