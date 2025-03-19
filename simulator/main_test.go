package main

import (
	"fmt"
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
	sim.advanceTime(0)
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

func TestGivenTestCases(t *testing.T) {
	filenames := []string{"TC1", "TC2", "TC3"}
	expectedResults := [][]*model.Task{
		{
			{Name: "T1", WCET: 1, BCET: 0, Period: 6, Deadline: 6, Priority: 1, WCRT: 10},
			{Name: "T2", WCET: 4, BCET: 3, Period: 60, Deadline: 60, Priority: 7, WCRT: 15},
			{Name: "T3", WCET: 1, BCET: 1, Period: 10, Deadline: 10, Priority: 2, WCRT: 7},
			{Name: "T4", WCET: 2, BCET: 1, Period: 12, Deadline: 12, Priority: 3, WCRT: 8},
			{Name: "T5", WCET: 2, BCET: 1, Period: 15, Deadline: 15, Priority: 4, WCRT: 7},
			{Name: "T6", WCET: 3, BCET: 1, Period: 20, Deadline: 20, Priority: 5, WCRT: 7},
			{Name: "T7", WCET: 4, BCET: 1, Period: 30, Deadline: 30, Priority: 6, WCRT: 11},
		},
		{
			{Name: "T1", WCET: 1, BCET: 0, Period: 15, Deadline: 15, Priority: 1, WCRT: 29},
			{Name: "T2", WCET: 2, BCET: 1, Period: 20, Deadline: 20, Priority: 2, WCRT: 26},
			{Name: "T3", WCET: 3, BCET: 2, Period: 25, Deadline: 25, Priority: 3, WCRT: 24},
			{Name: "T4", WCET: 4, BCET: 2, Period: 30, Deadline: 30, Priority: 4, WCRT: 22},
			{Name: "T5", WCET: 5, BCET: 3, Period: 50, Deadline: 50, Priority: 5, WCRT: 11},
			{Name: "T6", WCET: 5, BCET: 3, Period: 60, Deadline: 60, Priority: 6, WCRT: 14},
			{Name: "T7", WCET: 6, BCET: 4, Period: 75, Deadline: 75, Priority: 7, WCRT: 18},
			{Name: "T8", WCET: 9, BCET: 5, Period: 100, Deadline: 100, Priority: 8, WCRT: 24},
			{Name: "T9", WCET: 12, BCET: 3, Period: 120, Deadline: 120, Priority: 9, WCRT: 29},
			{Name: "T10", WCET: 11, BCET: 5, Period: 150, Deadline: 150, Priority: 10, WCRT: 35},
			{Name: "T11", WCET: 15, BCET: 6, Period: 300, Deadline: 300, Priority: 11, WCRT: 43},
		},
		{
			{Name: "T1", WCET: 3, BCET: 1, Period: 40, Deadline: 40, Priority: 1, WCRT: 50},
			{Name: "T2", WCET: 7, BCET: 2, Period: 80, Deadline: 80, Priority: 2, WCRT: 14},
			{Name: "T3", WCET: 13, BCET: 1, Period: 100, Deadline: 100, Priority: 3, WCRT: 23},
			{Name: "T4", WCET: 18, BCET: 3, Period: 160, Deadline: 160, Priority: 4, WCRT: 18},
			{Name: "T5", WCET: 22, BCET: 1, Period: 200, Deadline: 200, Priority: 5, WCRT: 24},
			{Name: "T6", WCET: 27, BCET: 5, Period: 300, Deadline: 300, Priority: 6, WCRT: 35},
			{Name: "T7", WCET: 29, BCET: 8, Period: 320, Deadline: 320, Priority: 7, WCRT: 48},
			{Name: "T8", WCET: 34, BCET: 10, Period: 400, Deadline: 400, Priority: 8, WCRT: 64},
			{Name: "T9", WCET: 35, BCET: 22, Period: 480, Deadline: 480, Priority: 9, WCRT: 89},
		},
	}
	for idx, testName := range filenames {

		filepath := fmt.Sprintf("../task-specifications/exercise-%s", testName)
		tasks, _ := utils.ReadTasks(filepath)
		sim := NewSimulator(1000, tasks, false, true, Poisson, 3)
		sim.Run()
		assert.Equal(t, expectedResults[idx], sim.GetTasks(), "WCRT differs")
	}
}

func TestGivenTestCasesWCET(t *testing.T) {
	filenames := []string{"TC1", "TC2", "TC3"}
	expectedResults := [][]*model.Task{
		{
			{Name: "T1", WCET: 1, BCET: 0, Period: 6, Deadline: 6, Priority: 1, WCRT: 12},
			{Name: "T2", WCET: 4, BCET: 3, Period: 60, Deadline: 60, Priority: 7, WCRT: 17},
			{Name: "T3", WCET: 1, BCET: 1, Period: 10, Deadline: 10, Priority: 2, WCRT: 9},
			{Name: "T4", WCET: 2, BCET: 1, Period: 12, Deadline: 12, Priority: 3, WCRT: 10},
			{Name: "T5", WCET: 2, BCET: 1, Period: 15, Deadline: 15, Priority: 4, WCRT: 9},
			{Name: "T6", WCET: 3, BCET: 1, Period: 20, Deadline: 20, Priority: 5, WCRT: 9},
			{Name: "T7", WCET: 4, BCET: 1, Period: 30, Deadline: 30, Priority: 6, WCRT: 13},
		},
		{
			{Name: "T1", WCET: 1, BCET: 0, Period: 15, Deadline: 15, Priority: 1, WCRT: 59},
			{Name: "T2", WCET: 2, BCET: 1, Period: 20, Deadline: 20, Priority: 2, WCRT: 56},
			{Name: "T3", WCET: 3, BCET: 2, Period: 25, Deadline: 25, Priority: 3, WCRT: 54},
			{Name: "T4", WCET: 4, BCET: 2, Period: 30, Deadline: 30, Priority: 4, WCRT: 54},
			{Name: "T5", WCET: 5, BCET: 3, Period: 50, Deadline: 50, Priority: 5, WCRT: 45},
			{Name: "T6", WCET: 5, BCET: 3, Period: 60, Deadline: 60, Priority: 6, WCRT: 47},
			{Name: "T7", WCET: 6, BCET: 4, Period: 75, Deadline: 75, Priority: 7, WCRT: 47},
			{Name: "T8", WCET: 9, BCET: 5, Period: 100, Deadline: 100, Priority: 8, WCRT: 48},
			{Name: "T9", WCET: 12, BCET: 3, Period: 120, Deadline: 120, Priority: 9, WCRT: 52},
			{Name: "T10", WCET: 11, BCET: 5, Period: 150, Deadline: 150, Priority: 10, WCRT: 58},
			{Name: "T11", WCET: 15, BCET: 6, Period: 300, Deadline: 300, Priority: 11, WCRT: 73},
		},
		{
			{Name: "T1", WCET: 3, BCET: 1, Period: 40, Deadline: 40, Priority: 1, WCRT: 151},
			{Name: "T2", WCET: 7, BCET: 2, Period: 80, Deadline: 80, Priority: 2, WCRT: 121},
			{Name: "T3", WCET: 13, BCET: 1, Period: 100, Deadline: 100, Priority: 3, WCRT: 114},
			{Name: "T4", WCET: 18, BCET: 3, Period: 160, Deadline: 160, Priority: 4, WCRT: 85},
			{Name: "T5", WCET: 22, BCET: 1, Period: 200, Deadline: 200, Priority: 5, WCRT: 83},
			{Name: "T6", WCET: 27, BCET: 5, Period: 300, Deadline: 300, Priority: 6, WCRT: 90},
			{Name: "T7", WCET: 29, BCET: 8, Period: 320, Deadline: 320, Priority: 7, WCRT: 119},
			{Name: "T8", WCET: 34, BCET: 10, Period: 400, Deadline: 400, Priority: 8, WCRT: 153},
			{Name: "T9", WCET: 35, BCET: 22, Period: 480, Deadline: 480, Priority: 9, WCRT: 188},
		},
	}
	for idx, testName := range filenames {

		filepath := fmt.Sprintf("../task-specifications/exercise-%s", testName)
		tasks, _ := utils.ReadTasks(filepath)
		sim := NewSimulator(1000, tasks, true, true, Poisson, 3)
		sim.Run()
		assert.Equal(t, expectedResults[idx], sim.GetTasks(), "WCRT differs")
	}
}

func TestTastSpecifications(t *testing.T) {
	filenames := []string{"TC1", "TC2", "TC3"}
	expectedResults := [][]*model.Task{
		{
			{Name: "T1", WCET: 1, BCET: 0, Period: 6, Deadline: 6, Priority: 1, WCRT: 12},
			{Name: "T2", WCET: 4, BCET: 3, Period: 60, Deadline: 60, Priority: 7, WCRT: 17},
			{Name: "T3", WCET: 1, BCET: 1, Period: 10, Deadline: 10, Priority: 2, WCRT: 9},
			{Name: "T4", WCET: 2, BCET: 1, Period: 12, Deadline: 12, Priority: 3, WCRT: 10},
			{Name: "T5", WCET: 2, BCET: 1, Period: 15, Deadline: 15, Priority: 4, WCRT: 9},
			{Name: "T6", WCET: 3, BCET: 1, Period: 20, Deadline: 20, Priority: 5, WCRT: 9},
			{Name: "T7", WCET: 4, BCET: 1, Period: 30, Deadline: 30, Priority: 6, WCRT: 13},
		},
		{
			{Name: "T1", WCET: 1, BCET: 0, Period: 15, Deadline: 15, Priority: 1, WCRT: 59},
			{Name: "T2", WCET: 2, BCET: 1, Period: 20, Deadline: 20, Priority: 2, WCRT: 56},
			{Name: "T3", WCET: 3, BCET: 2, Period: 25, Deadline: 25, Priority: 3, WCRT: 54},
			{Name: "T4", WCET: 4, BCET: 2, Period: 30, Deadline: 30, Priority: 4, WCRT: 54},
			{Name: "T5", WCET: 5, BCET: 3, Period: 50, Deadline: 50, Priority: 5, WCRT: 45},
			{Name: "T6", WCET: 5, BCET: 3, Period: 60, Deadline: 60, Priority: 6, WCRT: 47},
			{Name: "T7", WCET: 6, BCET: 4, Period: 75, Deadline: 75, Priority: 7, WCRT: 47},
			{Name: "T8", WCET: 9, BCET: 5, Period: 100, Deadline: 100, Priority: 8, WCRT: 48},
			{Name: "T9", WCET: 12, BCET: 3, Period: 120, Deadline: 120, Priority: 9, WCRT: 52},
			{Name: "T10", WCET: 11, BCET: 5, Period: 150, Deadline: 150, Priority: 10, WCRT: 58},
			{Name: "T11", WCET: 15, BCET: 6, Period: 300, Deadline: 300, Priority: 11, WCRT: 73},
		},
		{
			{Name: "T1", WCET: 3, BCET: 1, Period: 40, Deadline: 40, Priority: 1, WCRT: 151},
			{Name: "T2", WCET: 7, BCET: 2, Period: 80, Deadline: 80, Priority: 2, WCRT: 121},
			{Name: "T3", WCET: 13, BCET: 1, Period: 100, Deadline: 100, Priority: 3, WCRT: 114},
			{Name: "T4", WCET: 18, BCET: 3, Period: 160, Deadline: 160, Priority: 4, WCRT: 85},
			{Name: "T5", WCET: 22, BCET: 1, Period: 200, Deadline: 200, Priority: 5, WCRT: 83},
			{Name: "T6", WCET: 27, BCET: 5, Period: 300, Deadline: 300, Priority: 6, WCRT: 90},
			{Name: "T7", WCET: 29, BCET: 8, Period: 320, Deadline: 320, Priority: 7, WCRT: 119},
			{Name: "T8", WCET: 34, BCET: 10, Period: 400, Deadline: 400, Priority: 8, WCRT: 153},
			{Name: "T9", WCET: 35, BCET: 22, Period: 480, Deadline: 480, Priority: 9, WCRT: 188},
		},
	}
	for idx, testName := range filenames {

		filepath := fmt.Sprintf("../task-specifications/exercise-%s", testName)
		tasks, _ := utils.ReadTasks(filepath)
		sim := NewSimulator(1000, tasks, true, true, Poisson, 3)
		sim.Run()
		assert.Equal(t, expectedResults[idx], sim.GetTasks(), "WCRT differs")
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

			sim := NewSimulator(10000, tasks, false, true, Poisson, 3)
			sim.Run()

			// Verify that at least one task in the non-schedulable folder has WCRT > Deadline.
			missedDeadline := false
			for _, task := range sim.GetTasks() {
				if task.WCRT > task.Deadline {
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
// func TestSchedulableTaskSpecifications(t *testing.T) {
// 	schedulableDir := "../task-specifications/schedulable"
// 	files, err := os.ReadDir(schedulableDir)
// 	if err != nil {
// 		t.Fatalf("Failed to read schedulable directory: %v", err)
// 	}

// 	for _, file := range files {
// 		if filepath.Ext(file.Name()) == ".csv" {
// 			filePath := filepath.Join(schedulableDir, file.Name())
// 			tasks, err := utils.ReadTasks(filePath)
// 			if err != nil {
// 				t.Fatalf("Failed to read tasks from file %s: %v", file.Name(), err)
// 			}

// 			sim := NewSimulator(10000, tasks, false, true, Poisson, 3)
// 			sim.Run()

// 			// Verify that all tasks in the schedulable folder have WCRT <= Deadline.
// 			for _, task := range sim.GetTasks() {
// 				if task.WCRT > task.Deadline {
// 					t.Errorf(
// 						"Task specification in file %s is incorrectly classified: "+
// 							"Task %s has WCRT %d > Deadline %d, but it should be schedulable.",
// 						file.Name(), task.Name, task.WCRT, task.Deadline,
// 					)
// 				}
// 			}
// 		}
// 	}
// }
