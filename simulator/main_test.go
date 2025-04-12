package main

import (
	"container/heap"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func TestPriorityQueueEDF(t *testing.T) {
	pq := make(PriorityQueueEDF, 0)
	heap.Init(&pq)

	job := &Job{
		executionTime: 5,
		arrivalTime:   0,
		deadline:      40,
		task:          nil,
		component:     nil,
	}
	heap.Push(&pq, job)

	job2 := &Job{
		executionTime: 8,
		arrivalTime:   0,
		deadline:      60,
		task:          nil,
		component:     nil,
	}
	heap.Push(&pq, job2)

	job3 := &Job{
		executionTime: 10,
		arrivalTime:   0,
		deadline:      20,
		task:          nil,
		component:     nil,
	}
	heap.Push(&pq, job3)

	var lastDeadline = heap.Pop(&pq).(*Job).deadline
	for pq.Len() > 0 {
		deadline := heap.Pop(&pq).(*Job).deadline
		assert.LessOrEqualf(t, lastDeadline, deadline, "Priority is not ascending")
	}
}

// func TestPriorityQueueRM(t *testing.T) {
// 		dir := "task-specifications/2-small-test-case/"
// 	taskk, architecture, budget, _ := utils.ReadModels(dir+"tasks", dir+"architecture", dir+"budgets")
// 	_, _, task := convertToSim(architecture, budget, taskk)
// 	pq := make(PriorityQueueEDF, 0)
// 	heap.Init(&pq)
// 	a := [4]int{}
// 	i := 0
// 	for index, q := range task {
// 		fmt.Printf("%s\n", q.component.id)
// 		if q.component.id == "Camera_Sensor" {
// 			a[i] = index
// 			i++
// 			// fmt.Printf("%s\n", q.taskName)
// 			// taskkk := task[0]
// 			// job0 := &Job{
// 			// 	executionTime: taskkk.wcet,
// 			// 	arrivalTime:   0,
// 			// 	deadline:      taskkk.period,
// 			// 	task:          taskkk,
// 			// 	component:     nil,
// 			// }
// 			// heap.Push(&pq, job0)
// 		}

// 	}

// 	taskkk := task[a[0]]
// 	job0 := &Job{
// 		executionTime: taskkk.wcet,
// 		arrivalTime:   0,
// 		deadline:      taskkk.period,
// 		task:          taskkk,
// 		component:     nil,
// 	}
// 	heap.Push(&pq, job0)

// 	taskkk = task[a[1]]
// 	job1 := &Job{
// 		executionTime: taskkk.wcet,
// 		arrivalTime:   0,
// 		deadline:      taskkk.period,
// 		task:          taskkk,
// 		component:     nil,
// 	}
// 	heap.Push(&pq, job1)

// 	taskkk = task[a[2]]
// 	job2 := &Job{
// 		executionTime: taskkk.wcet,
// 		arrivalTime:   0,
// 		deadline:      taskkk.period,
// 		task:          taskkk,
// 		component:     nil,
// 	}
// 	heap.Push(&pq, job2)

// 	taskkk = task[a[3]]
// 	job3 := &Job{
// 		executionTime: taskkk.wcet,
// 		arrivalTime:   0,
// 		deadline:      taskkk.period,
// 		task:          taskkk,
// 		component:     nil,
// 	}
// 	heap.Push(&pq, job3)

// 	for pq.Len() > 0 {
// 		elem := heap.Pop(&pq).(*Job)
// 		fmt.Printf("\n%d, %s\n", elem.task.priority, elem.task.taskName)
// 	}
// }

func TestPriorityQueueEvent(t *testing.T) {
	pq := make(PriorityQueueEvent, 0)
	heap.Init(&pq)

	event := &Event{
		job:       nil,
		time:      3,
		eventType: "COMPLETED",
	}
	heap.Push(&pq, event)

	event2 := &Event{
		job:       nil,
		time:      2,
		eventType: "ARRIVAL",
	}
	heap.Push(&pq, event2)

	Event2 := &Event{
		job:       nil,
		time:      2,
		eventType: "COMPLETED",
	}
	heap.Push(&pq, Event2)

	Event3 := &Event{
		job:       nil,
		time:      2,
		eventType: "ARRIVAL",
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
			assert.True(t, lastType == eventType || lastType == "COMPLETED", "Completed is not before arrival")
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

	tasks, arcs, budgets, err := utils.ReadModels(pTasks, pArcs, pBuds)

	if err != nil {
		return
	}

	cores, components, ttask := convertToSim(arcs, budgets, tasks)

	fmt.Printf("%v %v %v", cores, components, ttask)
}
