package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func TestAdvanceTime(t *testing.T) {
	sim := Simulator{
		currentTime: 0,
	}
	assert.Equal(t, 0, sim.currentTime, "CurrentTime should be 0")
	sim.advanceTime()
	assert.Equal(t, 1, sim.currentTime, "CurrentTime should be 1, after calling AdvanceTime()")
}

func TestRun(t *testing.T) {
	tasks, _ := utils.ReadTasks("../task-specifications/test-1")
	sim := NewSimulator(60, tasks, false, true, Poisson, 3)

	sim.Run()

	expected := []*model.Task{
		{
			Name:     "T1",
			WCET:     1,
			BCET:     0,
			Period:   6,
			Deadline: 6,
			Priority: 1,
			WCRT:     1,
		},
		{
			Name:     "T2",
			WCET:     4,
			BCET:     3,
			Period:   60,
			Deadline: 60,
			Priority: 7,
			WCRT:     6,
		},
		{
			Name:     "T3",
			WCET:     1,
			BCET:     1,
			Period:   10,
			Deadline: 10,
			Priority: 2,
			WCRT:     2,
		},
	}

	assert.Equal(t, expected, sim.GetTasks(), "WCRT differs")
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

			sim := NewSimulator(1, tasks, true, true, Poisson, 1)
			sim.Run()

			// Verify that at least one task in the non-schedulable folder has WCRT > Deadline.
			missedDeadline := false
			for _, task := range sim.GetTasks() {
				if task.WCRT > task.Deadline || task.WCRT == 0 {
					missedDeadline = true
					break
				}
			}

			if !missedDeadline {
				t.Errorf(
					"Task specification in file %s is incorrectly classified: "+
						"All tasks have WCRT <= Deadline, but it should be non-schedulable.",
					file.Name(),
				)
			}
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

			sim := NewSimulator(1, tasks, true, true, Poisson, 1)
			sim.Run()

			// Verify that all tasks in the schedulable folder have WCRT <= Deadline.
			for _, task := range sim.GetTasks() {
				if task.WCRT > task.Deadline {
					t.Errorf(
						"Task specification in file %s is incorrectly classified: "+
							"Task %s has WCRT %d > Deadline %d, but it should be schedulable.",
						file.Name(), task.Name, task.WCRT, task.Deadline,
					)
				}
			}
		}
	}
}
