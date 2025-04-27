package main

import (
	"container/heap"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/logging"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

// Returns path to tasks, architecture and budgets
func getTaskSpecificationFiles() (string, string, string) {
	args := os.Args[1:]
	requiredFiles := []string{"tasks.csv", "architecture.csv", "budgets.csv"}
	missingFiles := []string{}
	fullPaths := []string{}

	if len(args) == 1 {
		dir := args[0]
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			fmt.Println("Invalid directory: ", dir)
			os.Exit(1)
		}

		for _, file := range requiredFiles {
			fullPath := filepath.Join(dir, file)
			fullPaths = append(fullPaths, fullPath)
			if _, err := os.Stat(fullPath); os.IsNotExist(err) {
				missingFiles = append(missingFiles, file)
			}
		}

		if len(missingFiles) != 0 {
			fmt.Println("Missing files:", missingFiles)
			os.Exit(1)
		}

	} else if len(args) == 3 {
		fullPaths = args
	} else {
		fmt.Println("Valid program arguments:")
		fmt.Println("  program <task-specification-directory>")
		fmt.Println("  program <tasks> <architecture> <budget>")
		os.Exit(1)
	}

	return fullPaths[0], fullPaths[1], fullPaths[2]
}

func main() {

	tasksFile, architectureFile, budgetsFile := getTaskSpecificationFiles()

	task_csv, archs, budgets, err := utils.ReadModels(tasksFile, architectureFile, budgetsFile)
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

	var coreExes []*Exe

	for _, core := range cores {
		eq := make(PriorityQueueEvent, 0)
		heap.Init(&eq)
		jq := make(PriorityQueueJob, 0)
		heap.Init(&jq)

		coreExe := &Exe{
			core:          core,
			component:     nil,
			currentJob:    nil,
			lastStartTime: 0.0,
			currentTime:   0.0,
			componentExes: []*Exe{},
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
			coreExe.componentExes = append(coreExe.componentExes, &Exe{
				component:     component,
				currentJob:    nil,
				lastStartTime: 0.0,
				currentTime:   0.0,
				eq:            &eq2,
				jq:            &jq2,
				logging:       *logging.NewLogger(component.id, logFile),
				core:          nil,
				componentExes: nil,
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
		coreExe.Run(false, coreExe.currentTime, 1000.0)
	}

	fmt.Printf("\n%-10s %10s %10s %10s\t %10s\n", "Tasks", "Avg", "Max", "Period", "Schedulable")
	fmt.Printf("%s\n", strings.Repeat("-", 65))

	for _, task := range tasks {
		fmt.Printf("%-10s %10.3f %10.3f %10.1f\t %-t\n", task.taskName, task.avgResponse, task.maxResponse, task.period, task.maxResponse <= task.period)
	}

	// for _, task := range tasks {
	// 	fmt.Printf("Task %s got avg: %f max: %f period: %f schedulable %t\n", task.taskName, task.avgResponse, task.maxResponse, task.period, task.maxResponse <= task.period)
	// }
}
