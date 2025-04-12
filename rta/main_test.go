package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

const floatRemovalFactor = 1000000.0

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

var (
	testFolder = flag.String("folder", "", "Specific test case folder to run (empty runs all)")
	timeout    = flag.Duration("timeout", 500*time.Second, "Test timeout duration")
)

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(m.Run())
}

func TestRTA(t *testing.T) {

	if *testFolder != "" {
		runTestCase(t, filepath.Join("../task-specifications", *testFolder))
	} else {
		runAllTestCases(t)
	}
}

func runAllTestCases(t *testing.T) {
	filepath.Walk("../task-specifications", func(path string, info os.FileInfo, err error) error {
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
}

func runTestCase(t *testing.T, testDir string) {
	done := make(chan bool)
	go func() {
		tasksPath := filepath.Join(testDir, "tasks.csv")
		archPath := filepath.Join(testDir, "architecture.csv")
		budgetsPath := filepath.Join(testDir, "budgets.csv")

		tasks, archs, budgets, err := utils.ReadModels(tasksPath, archPath, budgetsPath)
		if err != nil {
			t.Errorf("Failed to read input files: %v", err)
			done <- false
			return
		}

		// Convert values - same as in your working main function
		for _, core := range archs {
			for _, component := range budgets {
				component.BudgetInt = int(component.Budget * floatRemovalFactor)
				component.PeriodInt = int(component.Period * floatRemovalFactor)

				for _, task := range tasks {
					if component.CoreID == core.CoreID && task.ComponentID == component.ComponentID {
						task.PeriodInt = int(task.Period * floatRemovalFactor)
						task.WCETInt = int(task.WCET * floatRemovalFactor / core.SpeedFactor)
					}
				}
			}
		}

		rta := NewRTA(tasks, archs, budgets)
		result := rta.Run()

		caseName := filepath.Base(testDir)
		if expected, exists := testCases[caseName]; exists && result != expected {
			t.Errorf("Result mismatch for %s: got %v, want %v", caseName, result, expected)
		}
		done <- true
	}()

	select {
	case <-done:
	case <-time.After(*timeout):
		t.Fatalf("Timeout after %v for case: %s", *timeout, filepath.Base(testDir))
	}
}

func hasRequiredFiles(dir string) bool {
	for _, file := range []string{"tasks.csv", "architecture.csv", "budgets.csv"} {
		if _, err := os.Stat(filepath.Join(dir, file)); os.IsNotExist(err) {
			return false
		}
	}
	return true
}
