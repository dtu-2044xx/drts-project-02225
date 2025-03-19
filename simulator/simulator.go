package main

import (
	"math"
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
	iterations int
	// Used to check if a job is ready or has finished
	currentTime int
	// The list of tasks the simulator should use
	tasks []*model.Task
	// The list of jobs the simulator has created for all tasks
	jobs []Job
	// Whether or not the execution time always should be WCET
	useWorstCase bool
	// Whether or not the simulator's output should be deterministic or not
	deterministic bool
	// The amount of runs the simulator will do on a given taskset
	runs uint
	// Distribution type
	distribution DistributionType
}

func NewSimulator(iterations int, tasks []*model.Task, useWorstCase bool, deterministic bool, distribution DistributionType, runs uint) ISimulator {
	sim := Simulator{
		iterations:    iterations,
		currentTime:   0,
		tasks:         tasks,
		useWorstCase:  useWorstCase,
		deterministic: deterministic,
		distribution:  distribution,
		runs:          runs,
	}
	return &sim
}

// Advances the simulator's time, and returns how much it was changed by
func (s *Simulator) advanceTime(release int) int {
	delta := 0
	if release > s.currentTime {
		// If the current job has not been released yet, skip to when it's released
		delta = release - s.currentTime
	} else {
		delta = 1
	}
	s.currentTime += delta
	return delta
}

// Resets the variable attributes of the simulator to their initial values
func (s *Simulator) resetSimulator() {
	s.jobs = []Job{}
	s.currentTime = 0
}

// Given the simulator has tasks, create the jobs and sorts them
func (s *Simulator) InitJobs() {
	for _, task := range s.tasks {

		var executionTime int
		if s.useWorstCase {
			executionTime = task.WCET
		} else {
			if s.deterministic {
				r := rand.New(rand.NewPCG(1, 100))
				executionTime = r.IntN(task.WCET-task.BCET+1) + task.BCET
			} else {
				switch s.distribution {
				case Uniform:
					// Uniform distribution between BCET and WCET
					executionTime = rand.IntN(task.WCET-task.BCET+1) + task.BCET
				case Poisson:
					// Poisson distribution with lambda (Can be adjusted)
					lambda := float64(task.BCET+task.WCET) / 2.0
					poissonValue := poisson(lambda)
					executionTime = clamp(poissonValue, task.BCET, task.WCET)
				default:
					// Default to poisson distribution
					lambda := float64(task.BCET+task.WCET) / 2.0
					poissonValue := poisson(lambda)
					executionTime = clamp(poissonValue, task.BCET, task.WCET)
				}
			}
		}
		for j := 1; j <= s.iterations/task.Period; j++ {
			job := Job{
				AssociatedTask: task,
				Release:        task.Period * (j - 1),
				Time:           executionTime,
			}
			s.jobs = append(s.jobs, job)
		}
	}

	// Sort on first release/start time and then priority
	sort.Slice(s.jobs, func(i, j int) bool {
		if s.jobs[i].Release == s.jobs[j].Release {
			return s.jobs[i].AssociatedTask.Priority < s.jobs[j].AssociatedTask.Priority
		}
		return s.jobs[i].Release < s.jobs[j].Release
	})
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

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

func (s *Simulator) Run() {
	for range s.runs {
		s.InitJobs()
		for s.currentTime <= s.iterations && len(s.jobs) != 0 {
			currentJob := &s.jobs[0]
			delta := s.advanceTime(currentJob.Release)
			if currentJob.Release > s.currentTime-delta {
				continue
			}
			currentJob.Time -= delta
			if currentJob.Time <= 0 {
				currentJob.Response = s.currentTime - currentJob.Release
				if currentJob.Response > currentJob.AssociatedTask.WCRT {
					currentJob.AssociatedTask.WCRT = currentJob.Response
				}
				s.jobs = s.jobs[1:]
			}
		}
		s.resetSimulator()
	}
}

func (s *Simulator) GetTasks() []*model.Task {
	return s.tasks
}
