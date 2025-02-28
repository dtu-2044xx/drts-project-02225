package main

import (
	"math"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

type IRTA interface {
	Run() bool
}

type RTA struct {
	// List of tasks used for the real-time analysis
	Tasks []*model.Task
}

func NewRTA(tasks []*model.Task) IRTA {
	rta := RTA{Tasks: tasks}
	return &rta
}

// Sorts the RTA's tasks by decreasing priority. I.e. the highest priority task is the first element.
func (rta *RTA) SortTasks() {
	sort.Slice(rta.Tasks, func(i, j int) bool {
		return rta.Tasks[i].Priority < rta.Tasks[j].Priority
	})
}

// Runs the real-time analysis, and returns whether or not the tasks are schedulable
func (rta *RTA) Run() bool {
	rta.SortTasks()
	for i, t := range rta.Tasks {
		I := 0
		R_prev := -1
		for {
			R := I + t.WCET
			if R > t.Deadline {
				return false
			}
			I = 0
			for j := range i {
				I += int(math.Ceil(float64(R)/float64(rta.Tasks[j].Period))) * rta.Tasks[j].WCET
			}
			if R == R_prev {
				break
			}
			R_prev = R
		}
	}
	return true
}
