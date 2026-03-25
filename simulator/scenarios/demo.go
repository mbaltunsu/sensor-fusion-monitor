package scenarios

import "time"

// DemoScenario returns the canonical demo scenario:
//   - ALPHA-1   : aircraft patrol triangle over the LA basin
//   - CONVOY-1/2/3 : vehicle convoy along I-10 toward Downtown LA
//   - HOSTILE-UAV  : drone incursion from Riverside toward Downtown LA
func DemoScenario() *Scenario {
	return &Scenario{
		Name: "demo",
		Objects: []*SimObject{
			aircraft(),
			convoy("convoy-1", "CONVOY-1", 0.000),
			convoy("convoy-2", "CONVOY-2", 0.005),
			convoy("convoy-3", "CONVOY-3", 0.010),
			hostileUAV(),
		},
	}
}

func aircraft() *SimObject {
	return &SimObject{
		ID:      "alpha-1",
		Label:   "ALPHA-1",
		ObjType: "aircraft",
		Waypoints: []Waypoint{
			{Lat: 34.905, Lon: -117.884, Altitude: 9000},
			{Lat: 34.052, Lon: -118.244, Altitude: 9000},
			{Lat: 33.770, Lon: -118.194, Altitude: 8500},
		},
		SpeedMps: 250,
		Sensors:  []string{"gps", "radar"},
		Loop:     true,
	}
}

// convoy builds one of the three I-10 convoy vehicles.
// latOffset shifts the starting latitude southward so the vehicles are
// spaced ~500 m apart along the freeway.
func convoy(id, label string, latOffset float64) *SimObject {
	return &SimObject{
		ID:      id,
		Label:   label,
		ObjType: "vehicle",
		Waypoints: []Waypoint{
			{Lat: 34.055 - latOffset, Lon: -117.750, Altitude: 300},
			{Lat: 34.050, Lon: -117.900, Altitude: 290},
			{Lat: 34.045, Lon: -118.050, Altitude: 280},
			{Lat: 34.040, Lon: -118.150, Altitude: 270},
			{Lat: 34.052, Lon: -118.244, Altitude: 265},
		},
		SpeedMps: 25,
		Sensors:  []string{"gps", "thermal"},
		Loop:     false,
	}
}

func hostileUAV() *SimObject {
	return &SimObject{
		ID:      "hostile-uav",
		Label:   "HOSTILE-UAV",
		ObjType: "drone",
		Waypoints: []Waypoint{
			{Lat: 33.953, Lon: -117.396, Altitude: 200},
			{Lat: 33.980, Lon: -117.600, Altitude: 200},
			{Lat: 34.010, Lon: -117.900, Altitude: 200},
			{Lat: 34.040, Lon: -118.100, Altitude: 200},
			{Lat: 34.052, Lon: -118.244, Altitude: 200},
		},
		SpeedMps:   15,
		Sensors:    []string{"drone"}, // radar added at tick 30, thermal at tick 60
		Loop:       false,
		DelayStart: 30 * time.Second,
	}
}
