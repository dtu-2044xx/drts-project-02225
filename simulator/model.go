package main

import (
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/logging"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

type Scheduler string

const (
	EDF Scheduler = "EDF"
	RM  Scheduler = "RM"
)

type EventType string

const (
	ARRIVAL   EventType = "arrival"
	COMPLETED EventType = "completed"
)

type Event struct {
	job       *Job
	time      float64
	eventType EventType
	index     int // Needed for the priority queue
}

type Core struct {
	id          string
	speedFactor float64
	scheduler   Scheduler
	components  []*Component
}

type CoreExe struct {
	core          *Core
	currentJob    *Job
	lastStartTime float64
	currentTime   float64
	componentExes []*ComponentExe
	eq            *PriorityQueueEvent
	jq            *PriorityQueueJob
	logging       logging.Logging
}

type Component struct {
	id              string
	core            *Core
	scheduler       Scheduler
	budget          float64
	period          float64
	priority        int
	schedulable     bool
	tasks           []*Task
	nextArrivalTime float64
}

type Task struct {
	taskName        string
	wcet            float64
	component       *Component
	priority        int
	period          float64
	schedulable     bool
	avgResponse     float64
	maxResponse     float64
	sumResponse     float64
	responseCount   int
	nextArrivalTime float64
}

func (t *Task) UpdateResponseTime(responseTime float64) {
	t.responseCount++
	t.sumResponse += responseTime
	t.avgResponse = t.sumResponse / float64(t.responseCount)

	if responseTime > t.maxResponse {
		t.maxResponse = responseTime
	}
}

type Job struct {
	executionTime float64
	arrivalTime   float64
	deadline      float64
	task          *Task
	component     *Component
	completedEv   *Event
	componentExe  *ComponentExe
	index         int // Needed for the priority queue
}

type ComponentExe struct {
	component     *Component
	currentJob    *Job
	lastStartTime float64
	currentTime   float64
	eq            *PriorityQueueEvent
	jq            *PriorityQueueJob
	logging       logging.Logging
}

func convertToSim(arcs []*model.Architecture, budgets []*model.Budget, tasks []*model.Task) ([]*Core, []*Component, []*Task) {

	coreMap := make(map[string]*Core, len(arcs))
	componentMap := make(map[string]*Component, len(budgets))
	taskMap := make(map[string]*Task, len(tasks))

	for _, arc := range arcs {
		core := Core{
			speedFactor: arc.SpeedFactor,
			scheduler:   Scheduler(arc.Scheduler),
			id:          arc.CoreID,
		}

		coreMap[arc.CoreID] = &core
	}

	for _, budget := range budgets {

		component := Component{
			id:              budget.ComponentID,
			core:            coreMap[budget.CoreID],
			scheduler:       Scheduler(budget.Scheduler),
			budget:          budget.Budget,
			period:          budget.Period,
			priority:        budget.Priority,
			schedulable:     false,
			nextArrivalTime: budget.Period,
		}

		core := component.core
		core.components = append(core.components, &component)

		componentMap[budget.ComponentID] = &component
	}

	for _, task := range tasks {

		component := componentMap[task.ComponentID]

		t := Task{
			taskName:        task.Name,
			wcet:            task.WCET / component.core.speedFactor,
			component:       component,
			priority:        task.Priority,
			period:          task.Period,
			schedulable:     false,
			avgResponse:     0,
			maxResponse:     0,
			nextArrivalTime: task.Period,
		}
		component.tasks = append(component.tasks, &t)

		taskMap[task.Name] = &t
	}

	var cores []*Core
	for _, v := range coreMap {
		cores = append(cores, v)
	}

	var components []*Component
	for _, v := range componentMap {
		components = append(components, v)
	}

	var t []*Task
	for _, v := range taskMap {
		t = append(t, v)
	}

	return cores, components, t

}
