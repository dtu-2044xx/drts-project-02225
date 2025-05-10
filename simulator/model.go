package simulator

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

type Exe struct {
	core               *Core
	component          *Component
	currentJob         *Job
	currentTime        float64
	componentExes      []*Exe
	eq                 *PriorityQueueEvent
	logging            logging.Logging
	prevEvTime         float64
	totalTimeExecuting float64
	utilization        float64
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
	totalCoreSupply float64
	supply          []model.SDPoint
	totalDemand     float64
	demand          []model.SDPoint
	demandList      []demand
}

type demand struct {
	absoluteDeadline float64
	wcet             float64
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
	arrivals        []float64
	executionsStart []float64
	executionsStop  []float64
}

func (task *Task) addExecution(executionStartTime, executionStopTime float64, isComponent bool) {
	if isComponent {
		task.executionsStart = append(task.executionsStart, executionStartTime)
		task.executionsStop = append(task.executionsStop, executionStopTime)
	}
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
	componentExe  *Exe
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
			totalCoreSupply: 0,
			supply:          []model.SDPoint{},
			totalDemand:     0,
			demand:          []model.SDPoint{},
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

type TaskResult struct {
	Name        string  `json:"name"`
	ComponentID string  `json:"componentID"`
	CoreID      string  `json:"coreID"`
	AvgResponse float64 `json:"avgResponse"`
	MaxResponse float64 `json:"maxResponse"`
	Schedulable bool    `json:"schedulable"`
	Period      float64 `json:"period"`
}

type ComponentResult struct {
	ID     string `json:"id"`
	CoreID string `json:"coreID"`
}

type CoreResult struct {
	ID          string  `json:"id"`
	Utilization float64 `json:"utilization"`
}

type Result struct {
	Schedulable bool              `json:"schedulable"`
	Tasks       []TaskResult      `json:"tasks"`
	Components  []ComponentResult `json:"components"`
	Cores       []CoreResult      `json:"cores"`
}
