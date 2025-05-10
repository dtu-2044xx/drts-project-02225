package simulator

import (
	"math"
	"math/rand/v2"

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

type Distribution string

const (
	// Distribution defines the statistical model used to sample execution times between
	// Best-Case Execution Time (BCET, assumed 0 here) and Worst-Case Execution Time (WCET).
	//
	// - Uniform: Use when execution time is equally likely across the range [BCET, WCET].
	//   Suitable for simple simulations without specific skew or bias.
	//
	// - Poisson: Use when task execution times represent discrete events occurring at an average rate.
	//   This is useful when modeling bursty or request-based workloads (e.g., network packets).
	//
	// - Normal: Use when execution time naturally clusters around the mean.
	//   Suitable for workloads with consistent behavior but occasional variation.
	//   Assumes symmetric distribution, which may not fit all real-time systems.
	//
	// - Triangular: Use when limited data exists but you can estimate a minimum, maximum, and most likely value.
	//   Often used in early project planning or embedded systems with known best/worst and a likely execution case.

	Uniform    Distribution = "uniform"
	Poisson    Distribution = "poisson"
	Normal     Distribution = "normal"
	Triangular Distribution = "triangular"
)

type Event struct {
	job       *Job
	time      float64
	eventType EventType
	index     int // Needed for the priority queue
}

type Core struct {
	id                 string
	speedFactor        float64
	scheduler          Scheduler
	components         []*Component
	prevEvTime         float64
	totalTimeExecuting float64
	utilization        float64
}

type SimUnit struct {
	core              *Core
	component         *Component
	currentJob        *Job
	currentTime       float64
	componentSimUnits []*SimUnit
	eq                *PriorityQueueEvent
	currentEv         *Event
	logging           logging.Logging
	distribution      Distribution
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
	allResponses    []float64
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
	t.allResponses = append(t.allResponses, responseTime)
	t.responseCount++
	t.sumResponse += responseTime
	t.avgResponse = t.sumResponse / float64(t.responseCount)

	if responseTime > t.maxResponse {
		t.maxResponse = responseTime
	}
}

func (j *Job) setExecutionTime(distribution Distribution, useWorstCase bool) {
	bcet := 0.0
	wcet := j.task.wcet

	if useWorstCase {
		j.executionTime = wcet
	} else {
		switch distribution {
		case Uniform:
			// Uniform distribution between BCET and WCET (float64)
			j.executionTime = rand.Float64()*(wcet-bcet) + bcet

		case Poisson:
			// Poisson distribution with lambda (convert to float)
			lambda := (bcet + wcet) / 2.0
			poissonValue := float64(poisson(lambda))
			j.executionTime = clampFloat(poissonValue, bcet, wcet)

		case Normal:
			mean := (bcet + wcet) / 2.0
			stdDev := (wcet - bcet) / 6.0 // 99.7% of values within BCET-WCET
			normalVal := rand.NormFloat64()*stdDev + mean
			j.executionTime = clampFloat(normalVal, bcet, wcet)

		case Triangular:
			mid := (bcet + wcet) / 2.0
			j.executionTime = triangular(bcet, mid, wcet)

		default:
			// Default to Poisson
			lambda := (bcet + wcet) / 2.0
			poissonValue := float64(poisson(lambda))
			j.executionTime = clampFloat(poissonValue, bcet, wcet)
		}
	}
}

// Sample Poisson-distributed integer value
func poisson(lambda float64) int {
	L := math.Exp(-lambda)
	k := 0
	p := 1.0

	for p > L {
		k++
		p *= rand.Float64()
	}
	return k - 1
}

func triangular(min, mode, max float64) float64 {
	F := (mode - min) / (max - min)
	r := rand.Float64()
	if r < F {
		return min + math.Sqrt(r*(max-min)*(mode-min))
	}
	return max - math.Sqrt((1-r)*(max-min)*(max-mode))
}

// Clamp for float64
func clampFloat(value, min, max float64) float64 {
	return math.Max(min, math.Min(value, max))
}

type Job struct {
	executionTime    float64
	arrivalTime      float64
	deadline         float64
	task             *Task
	component        *Component
	completedEv      *Event
	componentSimUnit *SimUnit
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
