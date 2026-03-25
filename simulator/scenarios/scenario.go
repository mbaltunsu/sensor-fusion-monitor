package scenarios

import (
	"math"
	"time"
)

// Waypoint is a geographic position on a SimObject's path.
type Waypoint struct {
	Lat, Lon, Altitude float64
}

// SimObject represents a named entity being simulated (aircraft, vehicle, drone).
type SimObject struct {
	ID        string   // e.g., "alpha-1"
	Label     string   // e.g., "ALPHA-1"
	ObjType   string   // "aircraft", "vehicle", "drone"
	Waypoints []Waypoint
	SpeedMps  float64
	Sensors   []string // sensor types that detect this object: "gps", "radar", "drone", "thermal", "network"
	Loop      bool     // true = loop waypoints; false = stop at last waypoint

	// Runtime state (mutated by Tick)
	CurrentLat  float64
	CurrentLon  float64
	CurrentAlt  float64
	Heading     float64
	WaypointIdx int
	StartTime   time.Time
	Active      bool
	DelayStart  time.Duration // delay before this object starts moving/appearing
}

// Scenario groups a set of SimObjects under a named scenario.
type Scenario struct {
	Name    string
	Objects []*SimObject
}

// haversineDistance returns the great-circle distance in metres between two
// lat/lon points using the Haversine formula.
func haversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6_371_000.0 // metres
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadius * c
}

// bearingTo returns the initial bearing (degrees, 0 = north, clockwise) from
// (lat1, lon1) toward (lat2, lon2).
func bearingTo(lat1, lon1, lat2, lon2 float64) float64 {
	dLon := (lon2 - lon1) * math.Pi / 180
	lat1R := lat1 * math.Pi / 180
	lat2R := lat2 * math.Pi / 180
	y := math.Sin(dLon) * math.Cos(lat2R)
	x := math.Cos(lat1R)*math.Sin(lat2R) - math.Sin(lat1R)*math.Cos(lat2R)*math.Cos(dLon)
	deg := math.Atan2(y, x) * 180 / math.Pi
	return math.Mod(deg+360, 360)
}

// advancePosition moves (lat, lon) toward (targetLat, targetLon) by distanceM
// metres using a flat-earth approximation valid for short hops.
// Returns the new lat/lon and a boolean indicating whether the waypoint was reached.
func advancePosition(lat, lon, targetLat, targetLon, distanceM float64) (newLat, newLon float64, reached bool) {
	remaining := haversineDistance(lat, lon, targetLat, targetLon)
	if distanceM >= remaining {
		return targetLat, targetLon, true
	}
	// Flat-earth step: fraction of remaining distance
	frac := distanceM / remaining
	newLat = lat + (targetLat-lat)*frac
	newLon = lon + (targetLon-lon)*frac
	return newLat, newLon, false
}
