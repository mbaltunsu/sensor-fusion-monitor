package fusion

import (
	"math"
	"time"
)

// KalmanFilter tracks a single object in 2D (lat/lon) with a constant velocity
// motion model. State vector: [lat, lon, vlat, vlon].
type KalmanFilter struct {
	// State vector: [lat, lon, vlat, vlon]
	State [4]float64
	// Covariance matrix (4x4)
	P [4][4]float64
	// Process noise variance (applied per second of dt)
	Q float64
	// Measurement noise variance
	R float64
	// Time of last update
	LastUpdate time.Time
}

// NewKalmanFilter creates a KalmanFilter initialised to the given position with
// zero velocity. Covariance is seeded with moderate uncertainty.
func NewKalmanFilter(lat, lon float64, t time.Time) *KalmanFilter {
	kf := &KalmanFilter{
		Q:          1e-5,
		R:          1e-4,
		LastUpdate: t,
	}
	kf.State = [4]float64{lat, lon, 0, 0}

	// Initial covariance: low positional uncertainty, higher velocity uncertainty.
	kf.P[0][0] = 1e-4
	kf.P[1][1] = 1e-4
	kf.P[2][2] = 1.0
	kf.P[3][3] = 1.0
	return kf
}

// Predict returns the extrapolated (lat, lon) at time t using the current
// velocity estimate. It does not mutate state.
func (kf *KalmanFilter) Predict(t time.Time) (lat, lon float64) {
	dt := t.Sub(kf.LastUpdate).Seconds()
	if dt < 0 {
		dt = 0
	}
	lat = kf.State[0] + kf.State[2]*dt
	lon = kf.State[1] + kf.State[3]*dt
	return lat, lon
}

// Update incorporates a new (lat, lon) measurement at time t, running the full
// predict → update Kalman cycle.
func (kf *KalmanFilter) Update(lat, lon float64, t time.Time) {
	dt := t.Sub(kf.LastUpdate).Seconds()
	if dt < 0 {
		dt = 0
	}
	kf.LastUpdate = t

	// --- Predict step ---
	// State transition: x = F*x
	// F = [[1, 0, dt, 0],
	//      [0, 1, 0, dt],
	//      [0, 0, 1,  0],
	//      [0, 0, 0,  1]]
	predLat := kf.State[0] + kf.State[2]*dt
	predLon := kf.State[1] + kf.State[3]*dt
	predVLat := kf.State[2]
	predVLon := kf.State[3]

	// Predicted covariance: P = F*P*F' + Q*I
	// Applying F to P (constant velocity, process noise on all dimensions).
	var Ppred [4][4]float64
	// F*P
	var FP [4][4]float64
	FP[0][0] = kf.P[0][0] + dt*kf.P[2][0]
	FP[0][1] = kf.P[0][1] + dt*kf.P[2][1]
	FP[0][2] = kf.P[0][2] + dt*kf.P[2][2]
	FP[0][3] = kf.P[0][3] + dt*kf.P[2][3]
	FP[1][0] = kf.P[1][0] + dt*kf.P[3][0]
	FP[1][1] = kf.P[1][1] + dt*kf.P[3][1]
	FP[1][2] = kf.P[1][2] + dt*kf.P[3][2]
	FP[1][3] = kf.P[1][3] + dt*kf.P[3][3]
	FP[2][0] = kf.P[2][0]
	FP[2][1] = kf.P[2][1]
	FP[2][2] = kf.P[2][2]
	FP[2][3] = kf.P[2][3]
	FP[3][0] = kf.P[3][0]
	FP[3][1] = kf.P[3][1]
	FP[3][2] = kf.P[3][2]
	FP[3][3] = kf.P[3][3]

	// (F*P)*F' — F' transposes the F columns involving dt.
	Ppred[0][0] = FP[0][0] + dt*FP[0][2]
	Ppred[0][1] = FP[0][1] + dt*FP[0][3]
	Ppred[0][2] = FP[0][2]
	Ppred[0][3] = FP[0][3]
	Ppred[1][0] = FP[1][0] + dt*FP[1][2]
	Ppred[1][1] = FP[1][1] + dt*FP[1][3]
	Ppred[1][2] = FP[1][2]
	Ppred[1][3] = FP[1][3]
	Ppred[2][0] = FP[2][0] + dt*FP[2][2]
	Ppred[2][1] = FP[2][1] + dt*FP[2][3]
	Ppred[2][2] = FP[2][2]
	Ppred[2][3] = FP[2][3]
	Ppred[3][0] = FP[3][0] + dt*FP[3][2]
	Ppred[3][1] = FP[3][1] + dt*FP[3][3]
	Ppred[3][2] = FP[3][2]
	Ppred[3][3] = FP[3][3]

	// Add process noise (scaled by dt squared for position, dt for velocity).
	qPos := kf.Q * math.Max(dt*dt, 1e-9)
	qVel := kf.Q * math.Max(dt, 1e-9)
	Ppred[0][0] += qPos
	Ppred[1][1] += qPos
	Ppred[2][2] += qVel
	Ppred[3][3] += qVel

	// --- Update step ---
	// Measurement matrix H = [[1,0,0,0],[0,1,0,0]] (observe lat and lon only).
	// Innovation: y = z - H*x_pred
	innovLat := lat - predLat
	innovLon := lon - predLon

	// Innovation covariance: S = H*Ppred*H' + R*I (2x2 diagonal)
	sLat := Ppred[0][0] + kf.R
	sLon := Ppred[1][1] + kf.R

	// Kalman gain K = Ppred*H' * S^-1 (4x2, diagonal S simplifies to column division)
	kLat := [4]float64{
		Ppred[0][0] / sLat,
		Ppred[1][0] / sLat,
		Ppred[2][0] / sLat,
		Ppred[3][0] / sLat,
	}
	kLon := [4]float64{
		Ppred[0][1] / sLon,
		Ppred[1][1] / sLon,
		Ppred[2][1] / sLon,
		Ppred[3][1] / sLon,
	}

	// Updated state: x = x_pred + K*y
	kf.State[0] = predLat + kLat[0]*innovLat + kLon[0]*innovLon
	kf.State[1] = predLon + kLat[1]*innovLat + kLon[1]*innovLon
	kf.State[2] = predVLat + kLat[2]*innovLat + kLon[2]*innovLon
	kf.State[3] = predVLon + kLat[3]*innovLat + kLon[3]*innovLon

	// Updated covariance: P = (I - K*H) * Ppred
	// I - K*H affects rows 0..3 of columns 0 and 1 only.
	kf.P[0][0] = (1-kLat[0])*Ppred[0][0] - kLon[0]*Ppred[1][0]
	kf.P[0][1] = (1-kLon[0])*Ppred[0][1] - kLat[0]*Ppred[0][1]
	kf.P[0][2] = Ppred[0][2] - kLat[0]*Ppred[0][2] - kLon[0]*Ppred[1][2]
	kf.P[0][3] = Ppred[0][3] - kLat[0]*Ppred[0][3] - kLon[0]*Ppred[1][3]
	kf.P[1][0] = (1-kLat[1])*Ppred[1][0] - kLon[1]*Ppred[1][0]
	kf.P[1][1] = (1-kLon[1])*Ppred[1][1] - kLat[1]*Ppred[0][1]
	kf.P[1][2] = Ppred[1][2] - kLat[1]*Ppred[0][2] - kLon[1]*Ppred[1][2]
	kf.P[1][3] = Ppred[1][3] - kLat[1]*Ppred[0][3] - kLon[1]*Ppred[1][3]
	kf.P[2][0] = Ppred[2][0] - kLat[2]*Ppred[0][0] - kLon[2]*Ppred[1][0]
	kf.P[2][1] = Ppred[2][1] - kLat[2]*Ppred[0][1] - kLon[2]*Ppred[1][1]
	kf.P[2][2] = Ppred[2][2] - kLat[2]*Ppred[0][2] - kLon[2]*Ppred[1][2]
	kf.P[2][3] = Ppred[2][3] - kLat[2]*Ppred[0][3] - kLon[2]*Ppred[1][3]
	kf.P[3][0] = Ppred[3][0] - kLat[3]*Ppred[0][0] - kLon[3]*Ppred[1][0]
	kf.P[3][1] = Ppred[3][1] - kLat[3]*Ppred[0][1] - kLon[3]*Ppred[1][1]
	kf.P[3][2] = Ppred[3][2] - kLat[3]*Ppred[0][2] - kLon[3]*Ppred[1][2]
	kf.P[3][3] = Ppred[3][3] - kLat[3]*Ppred[0][3] - kLon[3]*Ppred[1][3]
}

// GetState returns a copy of the current state vector [lat, lon, vlat, vlon].
func (kf *KalmanFilter) GetState() []float64 {
	return []float64{kf.State[0], kf.State[1], kf.State[2], kf.State[3]}
}
