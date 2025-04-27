package main

import (
	"container/heap"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func TestPriorityQueueJobEDF(t *testing.T) {
	pq := make(PriorityQueueJob, 0)
	heap.Init(&pq)
	dir := "/workspaces/drts-project/task-specifications/2-small-test-case/"
	tasks, architecture, budget, _ := utils.ReadModels(dir+"tasks", dir+"architecture", dir+"budgets")
	_, _, taskss := convertToSim(architecture, budget, tasks)
	a := [5]int{}
	i := 0
	for index, task := range taskss {
		if task.component.id == "Image_Processor" {
			a[i] = index
			i++
		}
	}

	task := taskss[a[0]]
	job0 := &Job{
		executionTime: task.wcet,
		arrivalTime:   0,
		deadline:      task.period,
		task:          task,
		component:     nil,
	}
	heap.Push(&pq, job0)

	task = taskss[a[1]]
	job1 := &Job{
		executionTime: task.wcet,
		arrivalTime:   0,
		deadline:      task.period,
		task:          task,
		component:     nil,
	}
	heap.Push(&pq, job1)

	task = taskss[a[2]]
	job2 := &Job{
		executionTime: task.wcet,
		arrivalTime:   0,
		deadline:      task.period,
		task:          task,
		component:     nil,
	}
	heap.Push(&pq, job2)

	task = taskss[a[3]]
	job3 := &Job{
		executionTime: task.wcet,
		arrivalTime:   0,
		deadline:      task.period,
		task:          task,
		component:     nil,
	}
	heap.Push(&pq, job3)

	task = taskss[a[4]]
	job4 := &Job{
		executionTime: task.wcet,
		arrivalTime:   0,
		deadline:      task.period,
		task:          task,
		component:     nil,
	}
	heap.Push(&pq, job4)

	var lastDeadline = heap.Pop(&pq).(*Job).deadline
	for pq.Len() > 0 {
		deadline := heap.Pop(&pq).(*Job).deadline
		assert.LessOrEqualf(t, lastDeadline, deadline, "Deadline is not ascending")
	}
}

func TestPriorityQueueJobRM(t *testing.T) {
	pq := make(PriorityQueueJob, 0)
	heap.Init(&pq)
	dir := "/workspaces/drts-project/task-specifications/2-small-test-case/"
	tasks, architecture, budget, _ := utils.ReadModels(dir+"tasks", dir+"architecture", dir+"budgets")
	_, _, taskss := convertToSim(architecture, budget, tasks)
	a := [4]int{}
	i := 0
	for index, task := range taskss {
		if task.component.id == "Camera_Sensor" {
			a[i] = index
			i++
		}
	}

	task := taskss[a[0]]
	job0 := &Job{
		executionTime: task.wcet,
		arrivalTime:   0,
		deadline:      task.period,
		task:          task,
		component:     nil,
	}
	heap.Push(&pq, job0)

	task = taskss[a[1]]
	job1 := &Job{
		executionTime: task.wcet,
		arrivalTime:   0,
		deadline:      task.period,
		task:          task,
		component:     nil,
	}
	heap.Push(&pq, job1)

	task = taskss[a[2]]
	job2 := &Job{
		executionTime: task.wcet,
		arrivalTime:   0,
		deadline:      task.period,
		task:          task,
		component:     nil,
	}
	heap.Push(&pq, job2)

	task = taskss[a[3]]
	job3 := &Job{
		executionTime: task.wcet,
		arrivalTime:   0,
		deadline:      task.period,
		task:          task,
		component:     nil,
	}
	heap.Push(&pq, job3)

	var lastPriority = heap.Pop(&pq).(*Job).task.priority
	for pq.Len() > 0 {
		priority := heap.Pop(&pq).(*Job).task.priority
		assert.LessOrEqualf(t, lastPriority, priority, "Priority is not ascending")
	}
}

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

	for testCaseName, expectedResult := range testCases {
		testCasePath := fmt.Sprintf("../task-specifications/%s/", testCaseName)
		coreExes, tasks := NewSim(testCasePath, nil)
		for _, coreExe := range coreExes {
			coreExe.Run(false, coreExe.currentTime, 1000.0)
		}
		actualResult := true
		for _, task := range tasks {
			actualResult = actualResult && (task.maxResponse != 0.0 && task.maxResponse <= task.period)
		}
		if actualResult != expectedResult {
			t.Errorf("Result mismatch for %s: got %v, wanted %v", testCaseName, actualResult, expectedResult)
		}
	}
}
