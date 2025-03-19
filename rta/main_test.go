package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func TestGivenTestCases(t *testing.T) {
	filenames := []string{"TC1", "TC2", "TC3"}
	expectedResults := []bool{true, false, true}

	for idx, testName := range filenames {
		filepath := fmt.Sprintf("../task-specifications/exercise-%s", testName)
		tasks, _ := utils.ReadTasks(filepath)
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
			tasks, err := utils.ReadTasks(filePath)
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
			tasks, err := utils.ReadTasks(filePath)
			if err != nil {
				t.Fatalf("Failed to read tasks from file %s: %v", file.Name(), err)
			}

			rta := NewRTA(tasks)
			assert.True(t, rta.Run(), "RTA did not return true")

		}
	}
}
