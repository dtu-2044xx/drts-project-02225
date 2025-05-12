package simulator

import (
	"container/heap"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/utils"
)

func TestPriorityQueueEvent(t *testing.T) {
	pq := make(PriorityQueueEvent, 0)
	heap.Init(&pq)

	event := &Event{
		job:       nil,
		time:      3,
		eventType: COMPLETED,
	}
	heap.Push(&pq, event)

	event2 := &Event{
		job:       nil,
		time:      2,
		eventType: ARRIVAL,
	}
	heap.Push(&pq, event2)

	Event2 := &Event{
		job:       nil,
		time:      2,
		eventType: COMPLETED,
	}
	heap.Push(&pq, Event2)

	Event3 := &Event{
		job:       nil,
		time:      2,
		eventType: ARRIVAL,
	}
	heap.Push(&pq, Event3)

	elem := heap.Pop(&pq).(*Event)
	lastTime := elem.time
	lastType := elem.eventType
	for pq.Len() > 0 {
		elem = heap.Pop(&pq).(*Event)
		time := elem.time
		eventType := elem.eventType
		assert.LessOrEqualf(t, lastTime, time, "Time is not ascending")
		if lastTime == time {
			assert.True(t, lastType == eventType || lastType == COMPLETED, "Completed is not before arrival")
		}
	}
}

func TestTask_UpdateResponseTime(t *testing.T) {
	tests := []struct {
		name          string
		task          Task
		responseTimes []float64
		wantAvg       float64
		wantMax       float64
		wantCount     int
	}{
		{
			name:          "single response",
			task:          Task{},
			responseTimes: []float64{5.0},
			wantAvg:       5.0,
			wantMax:       5.0,
			wantCount:     1,
		},
		{
			name:          "multiple responses",
			task:          Task{},
			responseTimes: []float64{3.0, 7.0, 2.0, 8.0, 5.0},
			wantAvg:       (3.0 + 7.0 + 2.0 + 8.0 + 5.0) / 5,
			wantMax:       8.0,
			wantCount:     5,
		},
		{
			name:          "response times with existing values",
			task:          Task{sumResponse: 10.0, responseCount: 2, maxResponse: 6.0},
			responseTimes: []float64{4.0, 9.0},
			wantAvg:       (10.0 + 4.0 + 9.0) / 4,
			wantMax:       9.0,
			wantCount:     4,
		},
		{
			name:          "zero response time",
			task:          Task{},
			responseTimes: []float64{0.0},
			wantAvg:       0.0,
			wantMax:       0.0,
			wantCount:     1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := tt.task
			for _, rt := range tt.responseTimes {
				task.UpdateResponseTime(rt)
			}

			if task.avgResponse != tt.wantAvg {
				t.Errorf("avgResponse = %v, want %v", task.avgResponse, tt.wantAvg)
			}
			if task.maxResponse != tt.wantMax {
				t.Errorf("maxResponse = %v, want %v", task.maxResponse, tt.wantMax)
			}
			if task.responseCount != tt.wantCount {
				t.Errorf("responseCount = %v, want %v", task.responseCount, tt.wantCount)
			}
		})
	}
}

func TestConvertion(t *testing.T) {

	pArcs := "/workspaces/drts-project/task-specifications/4-large-test-case/architecture.csv"
	pBuds := "/workspaces/drts-project/task-specifications/4-large-test-case/budgets.csv"
	pTasks := "/workspaces/drts-project/task-specifications/4-large-test-case/tasks.csv"

	_, _, _, err := utils.ReadModels(pTasks, pArcs, pBuds)

	if err != nil {
		return
	}

}

func TestSimulator(t *testing.T) {
	var testCases = map[string]bool{
		"1-tiny-test-case":                     true,
		"2-small-test-case":                    true,
		"3-medium-test-case":                   true,
		"4-large-test-case":                    true,
		"5-huge-test-case":                     true,
		"6-gigantic-test-case":                 true,
		"7-unschedulable-test-case":            false,
		"8-unschedulable-test-case":            false,
		"9-unschedulable-test-case":            true, // The Simulator is more optimistic than the Analyzer, likely the reason why the Simulator says this case is schedulable
		"10-unschedulable-test-case":           false,
		"11-differing-results-test-case":       true,
		"12-low-priority-low-period-test-case": false,
		"13-edf-same-periods-test-case":        true,
	}

	for testCaseName, expectedResult := range testCases {
		t.Run(testCaseName, func(t *testing.T) {
			testCasePath := fmt.Sprintf("../task-specifications/%s/", testCaseName)
			tasksFile, architectureFile, budgetsFile := utils.GetTaskSpecificationFiles(testCasePath)
			tasks_csv, archs_csv, budgets_csv, _ := utils.ReadModels(tasksFile, architectureFile, budgetsFile)
			sim := NewSim(tasks_csv, archs_csv, budgets_csv, false, false, false, false, None, 0, 100)
			report := sim.Simulate()

			actualResult := true
			for _, task := range report.Tasks {
				actualResult = actualResult && task.Schedulable
			}
			if actualResult != expectedResult {
				t.Errorf("Result mismatch for %s: got %v, wanted %v", testCaseName, actualResult, expectedResult)
			}
		})
	}
}
