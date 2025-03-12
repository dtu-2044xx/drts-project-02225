package main

import (
	"math/rand/v2"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

type ISimulator interface {
	Run()
	GetTasks() []*model.Task
}

type Simulator struct {
	// Amount of loop iterations the simulator will use per run
	Iterations int
	// Used to check if a job is ready or has finished
	CurrentTime int
	// The list of tasks the simulator should use
	Tasks []*model.Task
	// The list of jobs the simulator has created for all tasks
	Jobs []Job
	// Whether or not the execution time always should be WCET
	useWorstCase bool
	// Whether or not the simulator's output should be deterministic or not
	Deterministic bool
	// The amount of runs the simulator will do on a given taskset
	Runs uint
}

func NewSimulator(iterations int, tasks []*model.Task, useWorstCase bool, deterministic bool, runs uint) ISimulator {
	sim := Simulator{
		Iterations:    iterations,
		CurrentTime:   0,
		Tasks:         tasks,
		useWorstCase:  useWorstCase,
		Deterministic: deterministic,
		Runs:          runs,
	}
	return &sim
}

// Advances the simulator's time, and returns how much it was changed by
func (s *Simulator) advanceTime() int {
	s.CurrentTime += 1
	return 1
}

// Resets the variable attributes of the simulator to their initial values
func (s *Simulator) resetSimulator() {
	s.Jobs = []Job{}
	s.CurrentTime = 0
}

// Given the simulator has tasks, create the jobs and sorts them
func (s *Simulator) InitJobs() {
	for _, task := range s.Tasks {

		var executionTime int
		if s.useWorstCase {
			executionTime = task.WCET
		} else {
			if s.Deterministic {
				r := rand.New(rand.NewPCG(1, 100))
				executionTime = r.IntN(task.WCET-task.BCET+1) + task.BCET
			} else {
				executionTime = rand.IntN(task.WCET-task.BCET+1) + task.BCET
			}
		}
		for j := 1; j <= s.Iterations/task.Period; j++ {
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

func (s *Simulator) Run() {
	for range s.Runs {
		s.InitJobs()
		for s.CurrentTime <= s.Iterations && len(s.Jobs) != 0 {
			currentJob := &s.Jobs[0]
			delta := s.advanceTime()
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
		s.resetSimulator()
	}
}

func (s *Simulator) GetTasks() []*model.Task {
	return s.Tasks
}
