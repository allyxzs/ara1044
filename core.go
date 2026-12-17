package main

import (
	"errors"
	"fmt"
	"math"
)

// Simplified, transparent wind-turbine model. It is a scenario toy for
// learning and rough comparison — not an engineering certification tool.
const (
	CutInMS  = 3.0
	CutOutMS = 25.0
	BaseCp   = 0.42 // power coefficient for a well-matched 3-blade rotor
	// Illustrative grid emission factor (kg CO2 per kWh). Real values vary
	// widely by country and hour; the UI/README say so explicitly.
	CO2KgPerKWh = 0.40
)

type Scenario struct {
	WindMS     float64 `json:"wind_ms"`
	Blades     int     `json:"blades"`
	RotorM     float64 `json:"rotor_m"`
	RatedKW    float64 `json:"rated_kw"`
	Hours      float64 `json:"hours"`
	AirDensity float64 `json:"air_density"`
}

type CurvePoint struct {
	WindMS  float64 `json:"wind_ms"`
	PowerKW float64 `json:"power_kw"`
}

type Result struct {
	Scenario       Scenario     `json:"scenario"`
	Status         string       `json:"status"` // calm | producing | rated | cutout
	PowerKW        float64      `json:"power_kw"`
	EnergyKWh      float64      `json:"energy_kwh"`
	CapacityFactor float64      `json:"capacity_factor"`
	SweptAreaM2    float64      `json:"swept_area_m2"`
	CO2AvoidedKg   float64      `json:"co2_avoided_kg_illustrative"`
	Curve          []CurvePoint `json:"curve"`
}

func DemoScenario() Scenario {
	return Scenario{WindMS: 8.5, Blades: 3, RotorM: 82, RatedKW: 2000, Hours: 24, AirDensity: 1.225}
}

func bladeFactor(blades int) (float64, error) {
	switch blades {
	case 2:
		return 0.92, nil
	case 3:
		return 1.00, nil
	case 4:
		return 0.96, nil
	case 5:
		return 0.90, nil
	}
	return 0, fmt.Errorf("blades must be between 2 and 5, got %d", blades)
}

func (s Scenario) Validate() error {
	if s.WindMS < 0 || s.WindMS > 40 {
		return errors.New("wind_ms must be between 0 and 40")
	}
	if _, err := bladeFactor(s.Blades); err != nil {
		return err
	}
	if s.RotorM < 1 || s.RotorM > 300 {
		return errors.New("rotor_m must be between 1 and 300")
	}
	if s.RatedKW <= 0 || s.RatedKW > 20000 {
		return errors.New("rated_kw must be between 0 (exclusive) and 20000")
	}
	if s.Hours <= 0 || s.Hours > 8760 {
		return errors.New("hours must be between 0 (exclusive) and 8760")
	}
	if s.AirDensity < 0.5 || s.AirDensity > 1.6 {
		return errors.New("air_density must be between 0.5 and 1.6")
	}
	return nil
}

// PowerKWAt returns electrical power at a given wind speed:
// P = min(rated, 0.5 * rho * A * v^3 * Cp), zero below cut-in / at cut-out.
func PowerKWAt(s Scenario, windMS float64) float64 {
	if windMS < CutInMS || windMS >= CutOutMS {
		return 0
	}
	factor, err := bladeFactor(s.Blades)
	if err != nil {
		return 0
	}
	area := math.Pi * math.Pow(s.RotorM/2, 2)
	raw := 0.5 * s.AirDensity * area * math.Pow(windMS, 3) * BaseCp * factor / 1000
	return math.Min(s.RatedKW, raw)
}

func Simulate(s Scenario) (Result, error) {
	if err := s.Validate(); err != nil {
		return Result{}, err
	}
	power := PowerKWAt(s, s.WindMS)
	status := "producing"
	switch {
	case s.WindMS < CutInMS:
		status = "calm"
	case s.WindMS >= CutOutMS:
		status = "cutout"
	case power >= s.RatedKW:
		status = "rated"
	}
	curve := make([]CurvePoint, 0, 26)
	for v := 0; v <= 25; v++ {
		curve = append(curve, CurvePoint{WindMS: float64(v), PowerKW: round2(PowerKWAt(s, float64(v)))})
	}
	energy := power * s.Hours
	return Result{
		Scenario: s, Status: status,
		PowerKW: round2(power), EnergyKWh: round2(energy),
		CapacityFactor: round4(power / s.RatedKW),
		SweptAreaM2:    round2(math.Pi * math.Pow(s.RotorM/2, 2)),
		CO2AvoidedKg:   round2(energy * CO2KgPerKWh),
		Curve:          curve,
	}, nil
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }
func round4(x float64) float64 { return math.Round(x*10000) / 10000 }
