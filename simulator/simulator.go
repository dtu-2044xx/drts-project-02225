package main

import (
	"math/rand/v2"
	"sort"
)

type Simulator struct {
	N           int
	CurrentTime int
	Tasks       []*Task
	Jobs        []Job
}

// Proceeds to the next cycle
func (s *Simulator) AdvanceTime() int {
	s.CurrentTime += 1
	return 1
}

// Given the simulator has tasks, create the jobs
func (s *Simulator) InitJobs(deterministic bool) {
	for _, task := range s.Tasks {

		var executionTime int
		if deterministic {
			r := rand.New(rand.NewPCG(1, 100))
			executionTime = r.IntN(task.WCET-task.BCET+1) + task.BCET
		} else {
			executionTime = rand.IntN(task.WCET-task.BCET+1) + task.BCET
		}

		for j := 1; j <= s.N/task.Period; j++ {
			job := Job{
				AssociatedTask: task,
				Release:        task.Period * (j - 1),
				Time:           executionTime,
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

func (s *Simulator) Run(deterministic bool) {
	s.InitJobs(deterministic)

	for s.CurrentTime <= s.N && len(s.Jobs) != 0 {
		currentJob := &s.Jobs[0]
		delta := s.AdvanceTime()
		if currentJob.Release > s.CurrentTime-delta {
			continue
		}
		currentJob.Time -= delta
		if currentJob.Time <= 0 {
			currentJob.Response = s.CurrentTime - currentJob.Release
			if currentJob.Response > currentJob.AssociatedTask.WCRT {
				currentJob.AssociatedTask.WCRT = currentJob.Response
			}
			s.Jobs = s.Jobs[1:]
		}
	}
}
