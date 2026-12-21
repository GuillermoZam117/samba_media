// Command openapi-check validates the OpenAPI v1 contract, its examples and
// backwards compatibility against the baseline. It exits non-zero on failure.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sambamedia/samba-media/openapi"
)

func main() {
	specPath := flag.String("spec", "", "path to a candidate OpenAPI YAML (default: embedded v1.yaml)")
	baselinePath := flag.String("baseline", "", "path to the baseline OpenAPI YAML (default: embedded v1.baseline.yaml)")
	flag.Parse()

	if err := run(*specPath, *baselinePath); err != nil {
		fmt.Fprintln(os.Stderr, "openapi-check: FAILED")
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(specPath, baselinePath string) error {
	currentRaw := openapi.SpecYAML
	if specPath != "" {
		raw, err := os.ReadFile(specPath)
		if err != nil {
			return fmt.Errorf("read spec: %w", err)
		}
		currentRaw = raw
	}
	baselineRaw := openapi.BaselineYAML
	if baselinePath != "" {
		raw, err := os.ReadFile(baselinePath)
		if err != nil {
			return fmt.Errorf("read baseline: %w", err)
		}
		baselineRaw = raw
	}

	current, err := openapi.Parse(currentRaw)
	if err != nil {
		return fmt.Errorf("current spec: %w", err)
	}
	baseline, err := openapi.Parse(baselineRaw)
	if err != nil {
		return fmt.Errorf("baseline spec: %w", err)
	}

	var problems []string
	if exProblems := openapi.ValidateExamples(current); len(exProblems) > 0 {
		problems = append(problems, exProblems...)
	}
	if breaking := openapi.CheckCompatibility(baseline, current); len(breaking) > 0 {
		problems = append(problems, breaking...)
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, "- "+p)
		}
		return fmt.Errorf("%d contract problem(s) found", len(problems))
	}

	paths := 0
	if current.Paths != nil {
		paths = current.Paths.Len()
	}
	schemas := 0
	if current.Components != nil {
		schemas = len(current.Components.Schemas)
	}
	fmt.Printf("openapi-check: OK (openapi=%s, paths=%d, schemas=%d, examples=valid, breaking_changes=0)\n",
		current.OpenAPI, paths, schemas)
	return nil
}
