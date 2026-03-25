package scenarios

import (
	"testing"
	"time"

	"github.com/sensor-fusion/shared/types"
)

// TestDemoScenarioObjectCount verifies DemoScenario has exactly 5 objects:
// 1 aircraft + 3 convoy + 1 drone.
func TestDemoScenarioObjectCount(t *testing.T) {
	sc := DemoScenario()
	if len(sc.Objects) != 5 {
		t.Fatalf("expected 5 objects, got %d", len(sc.Objects))
	}

	wantIDs := []string{"alpha-1", "convoy-1", "convoy-2", "convoy-3", "hostile-uav"}
	for i, obj := range sc.Objects {
		if obj.ID != wantIDs[i] {
			t.Errorf("object[%d]: want ID %q, got %q", i, wantIDs[i], obj.ID)
		}
	}
}

// TestManagerTickProducesEvents verifies that Tick returns events whose
// ObjectIDs correspond to the objects defined in the scenario.
func TestManagerTickProducesEvents(t *testing.T) {
	mgr := NewManager(DemoScenario())
	now := time.Now()
	events := mgr.Tick(now)

	if len(events) == 0 {
		t.Fatal("expected at least one event from first tick, got 0")
	}

	// Build set of valid object IDs (excluding hostile-uav which has a 30s delay).
	validIDs := map[string]bool{
		"alpha-1":  true,
		"convoy-1": true,
		"convoy-2": true,
		"convoy-3": true,
	}

	for _, ev := range events {
		if ev.ObjectID == "" {
			t.Errorf("event %s has empty ObjectID", ev.ID)
			continue
		}
		if !validIDs[ev.ObjectID] {
			t.Errorf("unexpected ObjectID %q in event %s", ev.ObjectID, ev.ID)
		}
	}
}

// TestObjectAdvancesAlongWaypoints verifies that an object's position changes
// after several ticks.
func TestObjectAdvancesAlongWaypoints(t *testing.T) {
	mgr := NewManager(DemoScenario())
	now := time.Now()

	// First tick initialises position.
	mgr.Tick(now)

	aircraft := mgr.scenario.Objects[0] // alpha-1
	initialLat := aircraft.CurrentLat
	initialLon := aircraft.CurrentLon

	// Run 10 more ticks, each 1 second apart.
	for i := 0; i < 10; i++ {
		now = now.Add(1 * time.Second)
		mgr.Tick(now)
	}

	if aircraft.CurrentLat == initialLat && aircraft.CurrentLon == initialLon {
		t.Error("aircraft position did not change after 10 ticks")
	}
}

// TestDroneDelayStart verifies that hostile-uav does not appear in the first
// 29 ticks (its DelayStart is 30 seconds).
func TestDroneDelayStart(t *testing.T) {
	mgr := NewManager(DemoScenario())
	now := time.Now()

	// Run 29 ticks (0 to 28 seconds).
	for tick := 0; tick < 29; tick++ {
		events := mgr.Tick(now)
		for _, ev := range events {
			if ev.ObjectID == "hostile-uav" {
				t.Errorf("tick %d: hostile-uav appeared before its 30s delay", tick)
			}
		}
		now = now.Add(1 * time.Second)
	}
}

// TestDroneSensorEscalation verifies that radar events appear for hostile-uav
// after tick 30, and thermal events after tick 60.
func TestDroneSensorEscalation(t *testing.T) {
	mgr := NewManager(DemoScenario())
	now := time.Now()

	hasEventType := func(events []types.SensorEvent, objID string, sType types.SensorType) bool {
		for _, ev := range events {
			if ev.ObjectID == objID && ev.Type == sType {
				return true
			}
		}
		return false
	}

	// Run 100 ticks, 1 second apart.
	var radarFirstTick, thermalFirstTick int = -1, -1

	for tick := 0; tick < 100; tick++ {
		events := mgr.Tick(now)

		if radarFirstTick == -1 && hasEventType(events, "hostile-uav", types.Radar) {
			radarFirstTick = tick
		}
		if thermalFirstTick == -1 && hasEventType(events, "hostile-uav", types.Thermal) {
			thermalFirstTick = tick
		}

		now = now.Add(1 * time.Second)
	}

	// Radar should appear at tick 30 (tickCount==30 when escalateUAVSensors fires;
	// the object becomes active at tick 30 which is when tickCount==30 in the loop).
	if radarFirstTick == -1 {
		t.Error("radar never detected hostile-uav within 100 ticks")
	} else if radarFirstTick < 30 {
		t.Errorf("radar detected hostile-uav too early at tick %d (want >= 30)", radarFirstTick)
	}

	if thermalFirstTick == -1 {
		t.Error("thermal never detected hostile-uav within 100 ticks")
	} else if thermalFirstTick < 60 {
		t.Errorf("thermal detected hostile-uav too early at tick %d (want >= 60)", thermalFirstTick)
	}

	if radarFirstTick != -1 && thermalFirstTick != -1 && radarFirstTick >= thermalFirstTick {
		t.Errorf("radar should appear before thermal: radar=%d, thermal=%d", radarFirstTick, thermalFirstTick)
	}
}
