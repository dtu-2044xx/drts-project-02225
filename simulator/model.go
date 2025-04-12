package main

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
}

type Core struct {
	speedFactor float64
	scheduler   Scheduler
}

type CoreExe struct {
	Exe
	core          *Core
	currentJob    Job
	lastStartTime float64
	currentTime   float64
	components    []*Component
}

type Component struct {
	id          string
	core        *CoreExe
	scheduler   Scheduler
	budget      float64
	period      float64
	schedulable bool
	tasks       []*Task
}

type Task struct {
	taskName    string
	wcet        float64
	component   *Component
	priority    float64
	period      float64
	schedulable bool
	avgResponse float64
	maxResponse float64
}

func (t *Task) AddResponseTimes(responseTime float64) {

}

type Job struct {
	executionTime float64
	arrivalTime   float64
	deadline      float64
	task          *Task
	component     *Component
}

type Exe interface {
	Run(deadline, currentTime float64)
}

type ComponentExe struct {
	Exe
	component     *Component
	currentJob    *Job
	lastStartTime float64
	currentTime   float64
}
