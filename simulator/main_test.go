package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func TestTest(t *testing.T) {
	expected := 3
	actual := 1 + 2
	assert.Equal(t, expected, actual, "1+2 is somehow not 3?")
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

	tasks, arcs, budgets, err := utils.ReadModels(pTasks, pArcs, pBuds)

	if err != nil {
		return
	}

	cores, components, ttask := convertToSim(arcs, budgets, tasks)

	fmt.Printf("%v %v %v", cores, components, ttask)
}
