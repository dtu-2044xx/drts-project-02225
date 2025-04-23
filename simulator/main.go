package main

import (
	"container/heap"
	"fmt"
	"os"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/logging"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func main() {
	// Check if at least 1 argument was given, besides the program's name
	if len(os.Args) < 4 {
		fmt.Println("Please provide a path to a csv file containing the taskset")
		fmt.Println("rta <path to csv file>")
		os.Exit(1)
	}

	// Use the first argument as a path to the taskset file
	task_csv, archs, budgets, err := utils.ReadModels(os.Args[1], os.Args[2], os.Args[3])
	if err != nil {
		fmt.Printf("Received error when reading CSV files: %s\n", err.Error())
		os.Exit(2)
	}

	logFile, err := os.OpenFile("sim.log", os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		fmt.Printf("Received error when opening log file: %s\n", err.Error())
		os.Exit(3)
	}
	defer logFile.Close()

	cores, _, tasks := convertToSim(archs, budgets, task_csv)

	var coreExes []*CoreExe

	for _, core := range cores {
		eq := make(PriorityQueueEvent, 0)
		heap.Init(&eq)
		jq := make(PriorityQueueJob, 0)
		heap.Init(&jq)

		coreExe := &CoreExe{
			core:          core,
			currentJob:    nil,
			lastStartTime: 0.0,
			currentTime:   0.0,
			componentExes: []*ComponentExe{},
			eq:            &eq,
			jq:            &jq,
			logging:       *logging.NewLogger(core.id, logFile),
		}

		coreExes = append(coreExes, coreExe)

		for _, component := range core.components {
			eq2 := make(PriorityQueueEvent, 0)
			heap.Init(&eq2)
			jq2 := make(PriorityQueueJob, 0)
			heap.Init(&jq2)
			coreExe.componentExes = append(coreExe.componentExes, &ComponentExe{
				component:     component,
				currentJob:    nil,
				lastStartTime: 0.0,
				currentTime:   0.0,
				eq:            &eq2,
				jq:            &jq2,
				logging:       *logging.NewLogger(component.id, logFile),
			})
		}
	}

	for _, coreExe := range coreExes {
		for _, componentExe := range coreExe.componentExes {
			job := &Job{
				executionTime: componentExe.component.budget,
				arrivalTime:   0.0,
				deadline:      componentExe.component.period,
				task:          nil,
				component:     componentExe.component,
				completedEv:   nil,
				componentExe:  componentExe,
			}

			event := &Event{
				job:       job,
				time:      job.arrivalTime,
				eventType: ARRIVAL,
			}

			heap.Push(coreExe.eq, event)

			for _, task := range componentExe.component.tasks {
				job := &Job{
					executionTime: task.wcet,
					arrivalTime:   0.0,
					deadline:      task.period,
					task:          task,
					component:     nil,
					completedEv:   nil,
					componentExe:  nil,
				}

				event := &Event{
					job:       job,
					time:      job.arrivalTime,
					eventType: ARRIVAL,
				}

				heap.Push(componentExe.eq, event)
			}
		}
		coreExe.Run(500.0)
	}

	for _, task := range tasks {
		fmt.Printf("Task %s got avg: %f max: %f period: %f schedulable %t\n", task.taskName, task.avgResponse, task.maxResponse, task.period, task.maxResponse <= task.period)
	}
}
