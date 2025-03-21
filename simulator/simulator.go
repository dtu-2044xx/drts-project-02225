package main

import (
	"container/list"
	"math"
	"math/rand/v2"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

type ISimulator interface {
	Run()
	GetTasks() []*model.Task
	GetResult() []*model.ResponseTimeRes
}

type Simulator struct {
	// Amount of loop iterations the simulator will use per run
	iterations int
	// Used to check if a job is ready or has finished
	currentTime int
	// The list of tasks the simulator should use
	tasks []*model.Task
	// The list of jobs the simulator has created for all tasks
	jobs *list.List
	// Whether or not the execution time always should be WCET
	useWorstCase bool
	// Whether or not the simulator's output should be deterministic or not
	deterministic bool
	// The amount of runs the simulator will do on a given taskset
	runs uint
	// Distribution type
	distribution DistributionType
	// Result for plotter
	result []*model.ResponseTimeRes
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
		jobs:          list.New(),
		result:        []*model.ResponseTimeRes{},
	}
	return &sim
}

// Advances the simulator's time, and returns how much it was changed by
func (s *Simulator) advanceTime() int {
	delta := 1

	// If there is no job to execute yet, skip to when the next one is released
	earliestJobRelease := s.jobs.Front().Value.(*Job).Release
	if s.currentTime < earliestJobRelease {
		delta = earliestJobRelease - s.currentTime
	}

	// Advance the time and return how much it was advanced
	s.currentTime = s.currentTime + delta
	return delta
}

// Resets the variable attributes of the simulator to their initial values
func (s *Simulator) resetSimulator() {
	s.jobs = list.New()
	s.currentTime = 0
	for _, task := range s.tasks {
		task.WCRTInCurRun = 0
	}
}

// Given the simulator has tasks, create the jobs and sorts them
func (s *Simulator) InitJobs() {
	jobsSlice := []*Job{}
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
			jobsSlice = append(jobsSlice, job)
		}
	}

	// Sort on first release/start time and then priority
	sort.Slice(jobsSlice, func(i, j int) bool {
		if jobsSlice[i].Release == jobsSlice[j].Release {
			return jobsSlice[i].AssociatedTask.Priority < jobsSlice[j].AssociatedTask.Priority
		}
		return jobsSlice[i].Release < jobsSlice[j].Release
	})

	for _, job := range jobsSlice {
		s.jobs.PushBack(job)
	}
}

func (s *Simulator) getJobElem() *list.Element {
	var highestPriorityJob *list.Element
	for jobElem := s.jobs.Front(); jobElem != nil; jobElem = jobElem.Next() {
		job := jobElem.Value.(*Job)
		if job.Release > s.currentTime {
			break
		}
		if highestPriorityJob == nil || job.AssociatedTask.Priority < highestPriorityJob.Value.(*Job).AssociatedTask.Priority {
			highestPriorityJob = jobElem
		}
	}
	return highestPriorityJob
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
		for s.currentTime <= s.iterations && s.jobs.Len() != 0 {
			currentJobElem := s.getJobElem()
			if currentJobElem != nil {
				currentJob := currentJobElem.Value.(*Job)
				currentJob.Time -= s.advanceTime()
				if currentJob.Time <= 0 {
					currentJob.Response = s.currentTime - currentJob.Release
					if currentJob.Response > currentJob.AssociatedTask.WCRTInCurRun {
						currentJob.AssociatedTask.WCRTInCurRun = currentJob.Response
					}
					if currentJob.Response > currentJob.AssociatedTask.WCRTForAllRuns {
						currentJob.AssociatedTask.WCRTForAllRuns = currentJob.Response
					}
					s.jobs.Remove(currentJobElem)
				}
			} else {
				s.advanceTime()
			}
		}
		s.saveResult()
		s.resetSimulator()
	}
}

func (s *Simulator) saveResult() {
	for i := range s.tasks {
		name := s.tasks[i].Name
		wcrt := s.tasks[i].WCRTInCurRun

		t := model.ResponseTimeRes{Name: name, WCRT: wcrt}
		s.result = append(s.result, &t)
	}
}

func (s *Simulator) GetResult() []*model.ResponseTimeRes {
	return s.result
}

func (s *Simulator) GetTasks() []*model.Task {
	return s.tasks
}
