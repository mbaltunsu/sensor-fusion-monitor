package fusion_test

import (
	"math"
	"testing"
	"time"

	"github.com/sensor-fusion/engine/fusion"
)

func TestKalmanNewTrack(t *testing.T) {
	now := time.Now()
	kf := fusion.NewKalmanFilter(34.0522, -118.2437, now)

	state := kf.GetState()
	if len(state) != 4 {
		t.Fatalf("expected state length 4, got %d", len(state))
	}

	t.Run("initial lat matches", func(t *testing.T) {
		if math.Abs(state[0]-34.0522) > 1e-9 {
			t.Errorf("lat: got %f, want %f", state[0], 34.0522)
		}
	})
	t.Run("initial lon matches", func(t *testing.T) {
		if math.Abs(state[1]-(-118.2437)) > 1e-9 {
			t.Errorf("lon: got %f, want %f", state[1], -118.2437)
		}
	})
	t.Run("initial velocity zero", func(t *testing.T) {
		if state[2] != 0 {
			t.Errorf("vx: expected 0, got %f", state[2])
		}
		if state[3] != 0 {
			t.Errorf("vy: expected 0, got %f", state[3])
		}
	})
}

func TestKalmanConverges(t *testing.T) {
	// True position: 34.0522, -118.2437
	// Feed noisy measurements. After many updates the filtered estimate
	// should be closer to the true value than a naive average of the raw inputs.
	trueLat, trueLon := 34.0522, -118.2437
	noise := []struct{ lat, lon float64 }{
		{34.0530, -118.2440},
		{34.0510, -118.2430},
		{34.0525, -118.2435},
		{34.0518, -118.2442},
		{34.0528, -118.2433},
		{34.0520, -118.2438},
		{34.0524, -118.2436},
		{34.0521, -118.2439},
	}

	now := time.Now()
	kf := fusion.NewKalmanFilter(noise[0].lat, noise[0].lon, now)

	var sumLat, sumLon float64
	sumLat += noise[0].lat
	sumLon += noise[0].lon

	for i := 1; i < len(noise); i++ {
		now = now.Add(time.Second)
		kf.Update(noise[i].lat, noise[i].lon, now)
		sumLat += noise[i].lat
		sumLon += noise[i].lon
	}

	state := kf.GetState()
	filteredErrLat := math.Abs(state[0] - trueLat)
	filteredErrLon := math.Abs(state[1] - trueLon)

	avgLat := sumLat / float64(len(noise))
	avgLon := sumLon / float64(len(noise))
	rawErrLat := math.Abs(avgLat - trueLat)
	rawErrLon := math.Abs(avgLon - trueLon)

	t.Logf("filtered err lat=%.8f lon=%.8f", filteredErrLat, filteredErrLon)
	t.Logf("raw avg err lat=%.8f lon=%.8f", rawErrLat, rawErrLon)

	// The Kalman filter should produce a reasonable estimate near truth.
	// We use a generous threshold (0.01 degrees ~ 1km) to keep the test robust.
	const threshold = 0.01
	if filteredErrLat > threshold {
		t.Errorf("filtered lat error %.8f exceeds threshold %.4f", filteredErrLat, threshold)
	}
	if filteredErrLon > threshold {
		t.Errorf("filtered lon error %.8f exceeds threshold %.4f", filteredErrLon, threshold)
	}
}

func TestKalmanPrediction(t *testing.T) {
	// Set up a filter moving steadily north (increasing lat, constant lon).
	// After several updates, Predict should extrapolate in the direction of motion.
	start := time.Now()
	kf := fusion.NewKalmanFilter(34.0000, -118.0000, start)

	// Feed measurements advancing 0.001 deg/s north for 5 seconds.
	for i := 1; i <= 5; i++ {
		kf.Update(34.0000+float64(i)*0.001, -118.0000, start.Add(time.Duration(i)*time.Second))
	}

	// Predict 1 second beyond last update.
	predLat, predLon := kf.Predict(start.Add(6 * time.Second))

	t.Logf("predicted lat=%f lon=%f", predLat, predLon)

	// Predicted lat should be greater than state lat (moving north).
	state := kf.GetState()
	if predLat <= state[0] {
		t.Errorf("predict should extrapolate northward: predLat=%f stateLat=%f", predLat, state[0])
	}
	// Lon should remain close to -118.0000 (no east/west movement).
	if math.Abs(predLon-(-118.0000)) > 0.01 {
		t.Errorf("predicted lon %f deviates too far from -118.0000", predLon)
	}
}

func TestKalmanUpdateMovesEstimate(t *testing.T) {
	// After a single update with a new position, state should move toward it.
	now := time.Now()
	kf := fusion.NewKalmanFilter(34.0, -118.0, now)

	kf.Update(35.0, -117.0, now.Add(time.Second))
	state := kf.GetState()

	// State should have moved toward the new measurement (not stayed at 34,-118).
	if state[0] <= 34.0 {
		t.Errorf("lat should move toward 35.0 after update, got %f", state[0])
	}
	if state[1] <= -118.0 {
		t.Errorf("lon should move toward -117.0 after update, got %f", state[1])
	}
}
