package main

import (
	"container/heap"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/logging"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/plotter"
)

func NewSim(nonArgPath string, logFile *os.File) ([]*Exe, []*Task, []*Component) {
	tasksFile, architectureFile, budgetsFile := utils.GetTaskSpecificationFiles(nonArgPath)

	task_csv, archs, budgets, err := utils.ReadModels(tasksFile, architectureFile, budgetsFile)
	if err != nil {
		fmt.Printf("Received error when reading CSV files: %s\n", err.Error())
		os.Exit(2)
	}

	cores, components, tasks := convertToSim(archs, budgets, task_csv)

	var coreExes []*Exe

	for _, core := range cores {
		eq := make(PriorityQueueEvent, 0)
		heap.Init(&eq)

		coreExe := &Exe{
			core:          core,
			component:     nil,
			currentJob:    nil,
			currentTime:   0.0,
			componentExes: []*Exe{},
			eq:            &eq,
			logging:       *logging.NewLogger(core.id, logFile),
		}

		coreExes = append(coreExes, coreExe)

		for _, component := range core.components {
			eq2 := make(PriorityQueueEvent, 0)
			heap.Init(&eq2)
			coreExe.componentExes = append(coreExe.componentExes, &Exe{
				component:     component,
				currentJob:    nil,
				currentTime:   0.0,
				eq:            &eq2,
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
	}
	return coreExes, tasks, components
}

func main() {
	config, err := LoadConfig("./simulator-config.yaml")
	if err != nil {
		panic(err)
	}
	var logFile *os.File

	if config.Features.CreateLogFiles {
		logFile, err = os.Create("sim.log")
		if err != nil {
			fmt.Printf("Received error when opening log file: %s\n", err.Error())
			os.Exit(3)
		}
		defer logFile.Close()
	}

	coreExes, tasks, components := NewSim("", logFile)

	var wg sync.WaitGroup

	for _, coreExe := range coreExes {
		var listOfPeriods []int
		for _, componentExe := range coreExe.componentExes {
			listOfPeriods = append(listOfPeriods, int(componentExe.component.period))
			for _, task := range componentExe.component.tasks {
				listOfPeriods = append(listOfPeriods, int(task.period))
			}
		}
		hyperperiod := float64(utils.LcmOfList(listOfPeriods))

		wg.Add(1)
		go func(ce *Exe) {
			defer wg.Done()
			ce.Run(false, coreExe.currentTime, hyperperiod)
		}(coreExe)
	}

	wg.Wait()

	fmt.Printf("\n%-10s %10s %10s %10s\t %10s\n", "Tasks", "Avg", "Max", "Period", "Schedulable")
	fmt.Printf("%s\n", strings.Repeat("-", 65))

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].taskName < tasks[j].taskName
	})
	caseIsSchedulable := true
	for _, task := range tasks {
		taskIsSchedulable := task.maxResponse != 0.0 && task.maxResponse <= task.period
		fmt.Printf("%-10s %10.3f %10.3f %10.1f\t %-t\n", task.taskName, task.avgResponse, task.maxResponse, task.period, taskIsSchedulable)
		if !taskIsSchedulable {
			caseIsSchedulable = false
		}
	}
	fmt.Printf("Case is schedulable: %t\n", caseIsSchedulable)

	// Save the demand and supply for each component
	for _, component := range components {
		// Create demand file
		path := fmt.Sprintf("./results/simulator/%s/demand.json", component.id)
		err := utils.WriteToJSONFile(path, component.demand)
		if err != nil {
			panic(err)
		}
		// Create supply file
		path = fmt.Sprintf("./results/simulator/%s/supply.json", component.id)
		err = utils.WriteToJSONFile(path, component.supply)
		if err != nil {
			panic(err)
		}
		plotter.PlotSupplyDemand()
	}

	// Time diagram
	// return
	timeData := map[string]plotter.TaskData{}
	for _, task := range tasks {
		minLength := min(len(task.executionsStart), len(task.executionsStop))

		for i := range minLength {

			task.executionsLength = append(task.executionsLength, task.executionsStop[i]-task.executionsStart[i])
		}

		var execution [][2]int
		for i := range minLength {
			execution = append(execution, [2]int{task.executionsStart[i], task.executionsLength[i]})
		}

		data := plotter.TaskData{
			Activations: task.activations,
			Executions:  execution,
			Color:       "mediumseagreen",
		}

		timeData[task.taskName] = data

	}

	plotter.PlotTimeDiagram(timeData)

}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
