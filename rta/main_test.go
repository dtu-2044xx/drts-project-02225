package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

const floatToIntFactor = 10 //for quick testing
// const floatToIntFactor = 10e6 //for precise testing

var testCases = map[string]bool{
	"1-tiny-test-case":           true,
	"2-small-test-case":          true,
	"3-medium-test-case":         true,
	"4-large-test-case":          true,
	"5-huge-test-case":           true,
	"6-gigantic-test-case":       true,
	"7-unschedulable-test-case":  false,
	"8-unschedulable-test-case":  false,
	"9-unschedulable-test-case":  false,
	"10-unschedulable-test-case": false,
}

var testFolder = flag.String("folder", "", "Specific test case folder to run")

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(m.Run())
}

func TestRTA(t *testing.T) {
	if *testFolder != "" {
		path := filepath.Join("../task-specifications", *testFolder)
		if !hasRequiredFiles(path) {
			t.Fatalf("Missing required files in %s", path)
		}
		runTestCase(t, path)
	} else {
		runAllTestCases(t)
	}
}

func runAllTestCases(t *testing.T) {
	err := filepath.Walk("../task-specifications", func(path string, info os.FileInfo, err error) error {
		if err != nil || !info.IsDir() || path == "../task-specifications" {
			return nil
		}

		caseName := filepath.Base(path)
		if _, exists := testCases[caseName]; exists && hasRequiredFiles(path) {
			t.Run(caseName, func(t *testing.T) {
				runTestCase(t, path)
			})
		}
		return nil
	})

	if err != nil {
		t.Errorf("Error walking test cases directory: %v", err)
	}
}

func runTestCase(t *testing.T, testDir string) {
	tasks, archs, budgets, err := utils.ReadModels(
		filepath.Join(testDir, "tasks.csv"),
		filepath.Join(testDir, "architecture.csv"),
		filepath.Join(testDir, "budgets.csv"),
	)
	if err != nil {
		t.Errorf("Failed to read input files: %v", err)
		return
	}

	// Convert float values to integers
	for i := range budgets {
		budgets[i].BudgetInt = int(budgets[i].Budget * floatToIntFactor)
		budgets[i].PeriodInt = int(budgets[i].Period * floatToIntFactor)
	}

	for i := range tasks {
		for _, core := range archs {
			for _, component := range budgets {
				if component.CoreID == core.CoreID && tasks[i].ComponentID == component.ComponentID {
					tasks[i].PeriodInt = int(tasks[i].Period * floatToIntFactor)
					tasks[i].WCETInt = int(tasks[i].WCET * floatToIntFactor / core.SpeedFactor)
				}
			}
		}
	}

	result := NewRTA(tasks, archs, budgets).Run()
	caseName := filepath.Base(testDir)

	if expected, exists := testCases[caseName]; exists && result != expected {
		t.Errorf("Result mismatch for %s: got %v, want %v", caseName, result, expected)
	}
}

func hasRequiredFiles(dir string) bool {
	required := []string{"tasks.csv", "architecture.csv", "budgets.csv"}
	for _, file := range required {
		if _, err := os.Stat(filepath.Join(dir, file)); os.IsNotExist(err) {
			return false
		}
	}
	return true
}
