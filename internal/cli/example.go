package cli

import (
	"context"

	"green-ampt/internal/infil"
)

func runExample(args []string) int {
	fs := flagSet("example")
	file := fs.String("file", "example/loam.json", "scenario JSON file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	scenario, err := infil.LoadScenario(*file)
	if err != nil {
		return fail(err)
	}
	result, err := infil.RunScenario(context.Background(), scenario)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func loadExample(path string) (infil.Scenario, error) {
	return infil.LoadScenario(path)
}

func printExampleList() int {
	for _, scenario := range infil.Examples() {
		result, err := infil.RunScenario(context.Background(), scenario)
		if err != nil {
			return fail(err)
		}
		if code := printJSON(result); code != 0 {
			return code
		}
	}
	return 0
}

func examplePaths() []string {
	return infil.ScenarioPaths()
}
