package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"green-ampt/internal/infil"
)

func loadScenarioJSON(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var value map[string]interface{}
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return value, nil
}

func saveScenarioJSON(path string, value map[string]interface{}) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func DefaultScenario() map[string]interface{} {
	scenario := infil.LoamExample()
	return map[string]interface{}{
		"name":   scenario.Name,
		"ks":     scenario.Params.Ks,
		"psi":    scenario.Params.Psi,
		"dtheta": scenario.Params.DTheta,
		"t":      scenario.T,
	}
}

func DescribeScenario(scenario infil.Scenario) string {
	return fmt.Sprintf("%s: t=%.4g s", scenario.Name, scenario.T)
}
