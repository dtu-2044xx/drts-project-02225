package main

import (
	"math"
	"math/rand/v2"
	"sort"

	"slices"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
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
	jobs []*Job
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
	listOfPeriods := []int{}
	for _, task := range tasks {
		listOfPeriods = append(listOfPeriods, task.Period)
	}
	sim := Simulator{
		iterations:    utils.LcmOfList(listOfPeriods) * iterations,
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
func (s *Simulator) advanceTime() int {
	s.currentTime = s.currentTime + 1
	return 1
}

// Resets the variable attributes of the simulator to their initial values
func (s *Simulator) resetSimulator() {
	s.jobs = []*Job{}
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
			job := &Job{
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

func (s *Simulator) getJob() (*Job, int) {
	var highestPriorityJob *Job
	var jobIdx int
	for idx, job := range s.jobs {
		if job.Release > s.currentTime {
			break
		}
		if highestPriorityJob == nil || job.AssociatedTask.Priority < highestPriorityJob.AssociatedTask.Priority {
			highestPriorityJob = job
			jobIdx = idx
		}
	}
	return highestPriorityJob, jobIdx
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
			currentJob, idx := s.getJob()
			if currentJob != nil {
				currentJob.Time -= s.advanceTime()
				if currentJob.Time <= 0 {
					currentJob.Response = s.currentTime - currentJob.Release
					if currentJob.Response > currentJob.AssociatedTask.WCRT {
						currentJob.AssociatedTask.WCRT = currentJob.Response
					}
					s.jobs = slices.Delete(s.jobs, idx, idx+1)
				}
			} else {
				s.advanceTime()
			}
		}
		s.resetSimulator()
	}
}

func (s *Simulator) GetTasks() []*model.Task {
	return s.tasks
}
