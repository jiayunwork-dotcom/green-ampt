package cli

import (
	"testing"

	"green-ampt/internal/infil"
)

func TestValidateParams(t *testing.T) {
	if err := validateParams(6.94e-6, 0.11, 0.25); err != nil {
		t.Fatal(err)
	}
	if err := validateParams(0, 0.11, 0.25); err == nil {
		t.Fatal("accepted Ks=0")
	}
}

func TestLoadExample(t *testing.T) {
	scenario, err := loadExample("../../example/loam.json")
	if err != nil {
		t.Fatal(err)
	}
	if scenario.T != 3600 || scenario.Params.Ks <= 0 {
		t.Fatalf("scenario = %+v", scenario)
	}
}

func TestExamplePaths(t *testing.T) {
	if len(examplePaths()) != 2 {
		t.Fatal("expected two example paths")
	}
}

func TestDefaultScenario(t *testing.T) {
	value := DefaultScenario()
	if value["ks"] == nil {
		t.Fatalf("value = %v", value)
	}
}

func TestParseFloat(t *testing.T) {
	value, err := parseFloat("6.94e-6", "ks")
	if err != nil {
		t.Fatal(err)
	}
	if value != 6.94e-6 {
		t.Fatalf("value = %g", value)
	}
}

func TestExampleInfilText(t *testing.T) {
	if exampleInfilText() == "" {
		t.Fatal("empty example text")
	}
}

func TestScenarioDescribe(t *testing.T) {
	scenario := infil.LoamExample()
	if DescribeScenario(scenario) == "" {
		t.Fatal("empty description")
	}
}
