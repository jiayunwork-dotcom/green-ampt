package infil

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

type Scenario struct {
	Name   string  `json:"name"`
	Params Params  `json:"params"`
	T      float64 `json:"t"`
	I      float64 `json:"i,omitempty"`
	Ponded bool    `json:"ponded,omitempty"`
}

func LoadScenario(path string) (Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Scenario{}, err
	}
	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return Scenario{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := ValidateParams(scenario.Params); err != nil {
		return Scenario{}, err
	}
	if err := ValidateTime(scenario.T); err != nil {
		return Scenario{}, err
	}
	return scenario, nil
}

func RunScenario(ctx context.Context, scenario Scenario) (Result, error) {
	return Evaluate(ctx, scenario.Params, scenario.T)
}

func SaveScenario(path string, scenario Scenario) error {
	data, err := json.MarshalIndent(scenario, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func LoamExample() Scenario {
	return Scenario{
		Name: "loam",
		Params: Params{
			Ks:     6.94e-6,
			Psi:    0.11,
			DTheta: 0.25,
		},
		T: 3600,
	}
}

func Examples() []Scenario {
	return []Scenario{
		LoamExample(),
		{
			Name:   "clay-loam",
			Params: Params{Ks: 1.39e-6, Psi: 0.21, DTheta: 0.3},
			T:      7200,
		},
		{
			Name:   "sandy-loam",
			Params: Params{Ks: 1.16e-5, Psi: 0.09, DTheta: 0.2},
			T:      1800,
		},
	}
}

func ScenarioPaths() []string {
	return []string{
		"example/loam.json",
		"example/ponded.json",
	}
}
