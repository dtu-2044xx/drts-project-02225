package analyzer

import (
	"path/filepath"
	"testing"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/utils"
)

var testCases = map[string]bool{
	"1-tiny-test-case":                     true,
	"2-small-test-case":                    true,
	"3-medium-test-case":                   true,
	"4-large-test-case":                    true,
	"5-huge-test-case":                     true,
	"6-gigantic-test-case":                 true,
	"7-unschedulable-test-case":            false,
	"8-unschedulable-test-case":            false,
	"9-unschedulable-test-case":            false,
	"10-unschedulable-test-case":           false,
	"11-differing-results-test-case":       false,
	"12-low-priority-low-period-test-case": false,
	"13-edf-same-periods-test-case":        false,
}

func TestAnalyzer(t *testing.T) {
	for name, expected := range testCases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("../task-specifications", name)
			tasks, archs, budgets, _ := utils.ReadModels(
				filepath.Join(path, "tasks.csv"),
				filepath.Join(path, "architecture.csv"),
				filepath.Join(path, "budgets.csv"),
			)

			if report := NewAnalyzer(tasks, archs, budgets, false).Run(); report.Schedulable != expected {
				t.Errorf("got %v, want %v", report.Schedulable, expected)
			}
		})
	}
}
