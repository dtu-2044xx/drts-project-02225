package main

import (
	"fmt"
	"math/rand/v2"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

type Job struct {
	AssociatedTask *model.Task
	Release        int
	Time           int
	Response       int
}

type Simulator struct {
	N           int
	CurrentTime int
	Tasks       []*model.Task
	Jobs        []Job
}

// Proceeds to the next cycle
func (s *Simulator) AdvanceTime() int {
	s.CurrentTime += 1
	return 1
}

// Given the simulator has tasks, create the jobs
func (s *Simulator) InitJobs() {
	for _, task := range s.Tasks {
		for j := 1; j <= s.N/task.Period; j++ {
			job := Job{
				AssociatedTask: task,
				Release:        task.Period * (j - 1),
				Time:           rand.IntN(task.WCET-task.BCET+1) + task.BCET,
			}
			s.Jobs = append(s.Jobs, job)
		}
	}

	// Sort on first release/start time and then priority
	sort.Slice(s.Jobs, func(i, j int) bool {
		if s.Jobs[i].Release == s.Jobs[j].Release {
			return s.Jobs[i].AssociatedTask.Priority < s.Jobs[j].AssociatedTask.Priority
		}
		return s.Jobs[i].Release < s.Jobs[j].Release
	})
}

func main() {
	sim := Simulator{
		N:           60,
		CurrentTime: 0,
		Tasks:       utils.ReadTasks("exercise-TC1"),
	}
	sim.InitJobs()

	for sim.CurrentTime <= sim.N && len(sim.Jobs) != 0 {
		currentJob := &sim.Jobs[0]
		delta := sim.AdvanceTime()
		if currentJob.Release > sim.CurrentTime-delta {
			continue
		}
		currentJob.Time -= delta
		if currentJob.Time <= 0 {
			currentJob.Response = sim.CurrentTime - currentJob.Release
			if currentJob.Response > currentJob.AssociatedTask.WCRT {
				currentJob.AssociatedTask.WCRT = currentJob.Response
			}
			sim.Jobs = sim.Jobs[1:]
		}
	}

	for _, t := range sim.Tasks {
		fmt.Printf("%+v\n", t)
	}
}
