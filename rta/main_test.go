package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

var expectedResults = map[string]bool{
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
	testFolder = flag.String("folder", "1-tiny-test-case", "Specific folder to test (relative to task-specifications)")
	// testFolder = flag.String("folder", "2-small-test-case", "Specific folder to test (relative to task-specifications)")
	// testFolder = flag.String("folder", "3-medium-test-case", "Specific folder to test (relative to task-specifications)")
	// testFolder = flag.String("folder", "4-large-test-case", "Specific folder to test (relative to task-specifications)")
	// testFolder = flag.String("folder", "5-huge-test-case", "Specific folder to test (relative to task-specifications)")
	// testFolder = flag.String("folder", "6-gigantic-test-case", "Specific folder to test (relative to task-specifications)")
	// testFolder = flag.String("folder", "7-unschedulable-test-case", "Specific folder to test (relative to task-specifications)")
	// testFolder = flag.String("folder", "8-unschedulable-test-case", "Specific folder to test (relative to task-specifications)")
	// testFolder = flag.String("folder", "9-unschedulable-test-case", "Specific folder to test (relative to task-specifications)")
	// testFolder = flag.String("folder", "10-unschedulable-test-case", "Specific folder to test (relative to task-specifications)")

	// testFolder = flag.String("folder", "", "Specific folder to test (relative to task-specifications)") //Running all test cases
	timeout = flag.Duration("timeout", 500*time.Second, "Test timeout duration")
)

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(m.Run())
}

func TestRTA(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping long-running test in short mode")
	}

	if *testFolder != "" {
		testSingleCase(t, filepath.Join("../task-specifications", *testFolder))
	} else {
		testAllCases(t)
	}
}

func testAllCases(t *testing.T) {
	rootDir := "../task-specifications"

	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() || path == rootDir {
			return nil
		}

		caseName := filepath.Base(path)
		if _, exists := expectedResults[caseName]; exists && hasRequiredFiles(path) {
			t.Run(caseName, func(t *testing.T) {
				testSingleCase(t, path)
			})
		}
		return nil
	})

	if err != nil {
		t.Fatalf("Error walking test directories: %v", err)
	}
}

func testSingleCase(t *testing.T, testDir string) {
	// Setup timeout control
	done := make(chan bool, 1)
	go func() {
		// Get file paths
		tasksPath := filepath.Join(testDir, "tasks.csv")
		archPath := filepath.Join(testDir, "architecture.csv")
		budgetsPath := filepath.Join(testDir, "budgets.csv")

		if !fileExists(tasksPath) || !fileExists(archPath) || !fileExists(budgetsPath) {
			t.Errorf("Missing required files in %s", testDir)
			done <- false
			return
		}

		// Read input files
		tasks, archs, budgets, err := utils.ReadModels(tasksPath, archPath, budgetsPath)
		if err != nil {
			t.Errorf("Failed to read input files: %v", err)
			done <- false
			return
		}

		// Convert values
		const floatRemovalFactor = 1000000.0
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

		// Run RTA analysis
		rta := NewRTA(tasks, archs, budgets)
		result := rta.Run()

		caseName := filepath.Base(testDir)
		if expected, exists := expectedResults[caseName]; exists {
			if result != expected {
				t.Errorf("RTA result mismatch for %s: got %v, want %v", caseName, result, expected)
			}
		} else {
			t.Logf("RTA result for %s: %v", caseName, result)
		}
		done <- true
	}()

	// Wait for completion or timeout
	select {
	case <-done:
		return
	case <-time.After(*timeout):
		t.Fatalf("Test timed out after %v for case: %s", *timeout, filepath.Base(testDir))
	}
}

func hasRequiredFiles(dir string) bool {
	requiredFiles := []string{"tasks.csv", "architecture.csv", "budgets.csv"}
	for _, file := range requiredFiles {
		if !fileExists(filepath.Join(dir, file)) {
			return false
		}
	}
	return true
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

/*
func TestGivenTestCases(t *testing.T) {
	filenames := []string{"TC1", "TC2", "TC3"}
	expectedResults := []bool{true, false, true}

	for idx, testName := range filenames {
		filepath := fmt.Sprintf("../task-specifications/exercise-%s", testName)
		tasks, _ := utils.ReadModels(filepath)
		rta := NewRTA(tasks)
		assert.Equal(t, expectedResults[idx], rta.Run(), "RTA did not return true")
	}
}

// TestNonSchedulableTaskSpecifications checks if all task specifications in the "non-schedulable" folder are indeed non-schedulable according to our the simulator.
func TestNonSchedulableTaskSpecifications(t *testing.T) {
	nonSchedulableDir := "../task-specifications/not_schedulable"
	files, err := os.ReadDir(nonSchedulableDir)
	if err != nil {
		t.Fatalf("Failed to read non-schedulable directory: %v", err)
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".csv" {
			filePath := filepath.Join(nonSchedulableDir, file.Name())
			tasks, err := utils.ReadModels(filePath)
			if err != nil {
				t.Fatalf("Failed to read tasks from file %s: %v", file.Name(), err)
			}

			rta := NewRTA(tasks)
			assert.False(t, rta.Run(), "RTA did not return true")
		}
	}
}

// TestSchedulableTaskSpecifications checks if all task specifications in the "schedulable" folder are indeed classified as schedulable by our simulator.
func TestSchedulableTaskSpecifications(t *testing.T) {
	schedulableDir := "../task-specifications/schedulable"
	files, err := os.ReadDir(schedulableDir)
	if err != nil {
		t.Fatalf("Failed to read schedulable directory: %v", err)
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".csv" {
			filePath := filepath.Join(schedulableDir, file.Name())
			tasks, err := utils.ReadModels(filePath)
			if err != nil {
				t.Fatalf("Failed to read tasks from file %s: %v", file.Name(), err)
			}

			rta := NewRTA(tasks)
			assert.True(t, rta.Run(), "RTA did not return true")

		}
	}
}
*/
