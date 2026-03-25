package scenarios

import (
	"time"

	"github.com/sensor-fusion/shared/types"
)

// ScenarioManager advances a Scenario one tick at a time and emits SensorEvents.
type ScenarioManager struct {
	scenario  *Scenario
	startTime time.Time
	lastTick  time.Time
	tickCount int
	started   bool
}

// NewManager creates a ScenarioManager for the given Scenario.
func NewManager(scenario *Scenario) *ScenarioManager {
	return &ScenarioManager{scenario: scenario}
}

// Tick advances all SimObjects by one time step and returns the generated
// SensorEvents for this tick.
func (m *ScenarioManager) Tick(now time.Time) []types.SensorEvent {
	if !m.started {
		m.startTime = now
		m.lastTick = now
		m.started = true
		for _, obj := range m.scenario.Objects {
			if len(obj.Waypoints) == 0 {
				continue
			}
			wp := obj.Waypoints[0]
			obj.CurrentLat = wp.Lat
			obj.CurrentLon = wp.Lon
			obj.CurrentAlt = wp.Altitude
			obj.WaypointIdx = 0
			obj.StartTime = now
		}
	}

	dt := now.Sub(m.lastTick).Seconds()
	if dt <= 0 {
		dt = 1.0
	}
	m.lastTick = now
	elapsed := now.Sub(m.startTime)

	var events []types.SensorEvent

	for _, obj := range m.scenario.Objects {
		// Honour DelayStart — skip until the delay has elapsed.
		if elapsed < obj.DelayStart {
			continue
		}

		// Mark object active on its first eligible tick.
		if !obj.Active {
			obj.Active = true
			// Initialise position from first waypoint (already done in started block,
			// but guard here for late-starting objects).
			if len(obj.Waypoints) > 0 {
				wp := obj.Waypoints[0]
				obj.CurrentLat = wp.Lat
				obj.CurrentLon = wp.Lon
				obj.CurrentAlt = wp.Altitude
				obj.WaypointIdx = 0
			}
		}

		// Dynamically escalate sensors for HOSTILE-UAV.
		if obj.ID == "hostile-uav" {
			m.escalateUAVSensors(obj)
		}

		// Advance position toward current waypoint.
		m.advanceObject(obj, dt)

		// Generate sensor detections.
		for _, sensorType := range obj.Sensors {
			var ev types.SensorEvent
			switch sensorType {
			case "gps":
				ev = detectWithGPS(obj, now)
			case "radar":
				ev = detectWithRadar(obj, now)
			case "drone":
				ev = detectWithDroneSensor(obj, now, m.tickCount)
			case "thermal":
				ev = detectWithThermal(obj, now)
			case "network":
				ev = detectWithNetwork(obj, now)
			default:
				continue
			}
			events = append(events, ev)
		}
	}

	m.tickCount++
	return events
}

// advanceObject moves obj one dt-second step along its waypoint path.
func (m *ScenarioManager) advanceObject(obj *SimObject, dt float64) {
	if len(obj.Waypoints) == 0 {
		return
	}

	distanceM := obj.SpeedMps * dt
	remaining := distanceM

	for remaining > 0 {
		if obj.WaypointIdx >= len(obj.Waypoints) {
			// Past end; stay put.
			break
		}

		target := obj.Waypoints[obj.WaypointIdx]

		// Update heading before moving.
		obj.Heading = bearingTo(obj.CurrentLat, obj.CurrentLon, target.Lat, target.Lon)

		segDist := haversineDistance(obj.CurrentLat, obj.CurrentLon, target.Lat, target.Lon)

		if remaining >= segDist {
			// Reached this waypoint; consume the segment distance and advance.
			remaining -= segDist
			obj.CurrentLat = target.Lat
			obj.CurrentLon = target.Lon
			obj.CurrentAlt = target.Altitude

			nextIdx := obj.WaypointIdx + 1
			if nextIdx >= len(obj.Waypoints) {
				if obj.Loop {
					obj.WaypointIdx = 0
				} else {
					obj.WaypointIdx = len(obj.Waypoints) // sentinel: at end
					break
				}
			} else {
				obj.WaypointIdx = nextIdx
			}
		} else {
			// Partial step within this segment.
			newLat, newLon, _ := advancePosition(
				obj.CurrentLat, obj.CurrentLon,
				target.Lat, target.Lon,
				remaining,
			)
			// Interpolate altitude linearly.
			if segDist > 0 {
				frac := remaining / segDist
				obj.CurrentAlt += (target.Altitude - obj.CurrentAlt) * frac
			}
			obj.CurrentLat = newLat
			obj.CurrentLon = newLon
			break
		}
	}
}

// escalateUAVSensors adds radar (after tick 30) and thermal (after tick 60)
// to the HOSTILE-UAV sensor list.
func (m *ScenarioManager) escalateUAVSensors(obj *SimObject) {
	if m.tickCount == 30 {
		if !hasSensor(obj, "radar") {
			obj.Sensors = append(obj.Sensors, "radar")
		}
	}
	if m.tickCount == 60 {
		if !hasSensor(obj, "thermal") {
			obj.Sensors = append(obj.Sensors, "thermal")
		}
	}
}

// Reset returns all SimObjects to their initial state and resets tick count to
// zero. After Reset, the next Tick call re-initialises the start time as if the
// scenario just began.
func (m *ScenarioManager) Reset() {
	m.started = false
	m.tickCount = 0
	m.startTime = time.Time{}
	m.lastTick = time.Time{}
	for _, obj := range m.scenario.Objects {
		obj.Active = false
		obj.WaypointIdx = 0
		obj.CurrentLat = 0
		obj.CurrentLon = 0
		obj.CurrentAlt = 0
		obj.Heading = 0
		obj.StartTime = time.Time{}
		// Re-seed initial sensor list from the demo definition by resetting any
		// escalated sensors. Only keep the canonical first sensor set.
		obj.Sensors = canonicalSensors(obj)
	}
}

// canonicalSensors returns the original sensor list for known object types.
// This is used by Reset so that escalated sensors (e.g., hostile-uav gaining
// "radar" at tick 30) are stripped back to their starting set.
func canonicalSensors(obj *SimObject) []string {
	switch obj.ID {
	case "hostile-uav":
		return []string{"drone"}
	default:
		// For all other objects, the sensor list is never mutated, so return a
		// copy of the current list (which is still the original).
		result := make([]string, len(obj.Sensors))
		copy(result, obj.Sensors)
		return result
	}
}

// hasSensor reports whether obj already has the given sensor type in its list.
func hasSensor(obj *SimObject, sensorType string) bool {
	for _, s := range obj.Sensors {
		if s == sensorType {
			return true
		}
	}
	return false
}
