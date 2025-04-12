package main

import "gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/logging"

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
	core          *Core
	currentJob    *Job
	lastStartTime float64
	currentTime   float64
	components    []*Component
	eq            EventQueue
	jq            JobQueue
	logging       logging.Logging
}

type Component struct {
	id              string
	core            *CoreExe
	scheduler       Scheduler
	budget          float64
	period          float64
	schedulable     bool
	tasks           []*Task
	nextArrivalTime float64
	priority        float64
}

type Task struct {
	taskName        string
	wcet            float64
	component       *Component
	priority        float64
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
}

type ComponentExe struct {
	component     *Component
	currentJob    *Job
	lastStartTime float64
	currentTime   float64
	eq            EventQueue
	jq            JobQueue
	logging       logging.Logging
}

type EventQueue []*Event

type JobQueue []*Job

func (eq *EventQueue) Pop() *Event
func (eq *EventQueue) Push(ev *Event)
func (eq *EventQueue) Update(ev *Event, time float64)
func (jq *JobQueue) Pop() *Job
func (jq *JobQueue) Push(job *Job)
