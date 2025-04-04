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
	time      uint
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
	lastStartTime uint
	currentTime   uint
	components    []Component
}

type Component struct {
	id          string
	core        *CoreExe
	scheduler   Scheduler
	budget      uint
	period      uint
	schedulable bool
	tasks       []Task
}

type Task struct {
	taskName    string
	wcet        uint
	component   *Component
	priority    uint
	period      uint
	schedulable bool
	avgResponse float64
	maxResponse uint
}

type Job struct {
	executionTime uint
	arrivalTime   uint
	deadline      uint
	task          *Task
	component     *Component
}

type Queue interface {
	Push(job Job)
	Pop() Job
}

type Exe interface {
	Run(deadline, currentTime uint)
}

type ComponentExe struct {
	Exe
	component     *Component
	currentJob    *Job
	lastStartTime uint
	currentTime   uint
}

type RMQueue struct {
	Queue
}

type EDFQueue struct {
	Queue
}

type EventQueue struct {
	Queue
}
