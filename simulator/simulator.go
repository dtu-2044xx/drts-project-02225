package simulator

import (
	"container/heap"
	"fmt"
	"os"
	"sync"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/logging"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/plotter"
)

type Simulator struct {
	coreExes         []*Exe
	Tasks            []*Task
	Components       []*Component
	saveDemandSupply bool
	makeTimeDiagram  bool
}

func NewSim(task_csv []*model.Task, archs []*model.Architecture, budgets []*model.Budget, createLogFile, saveDemandSupply bool, makeTimeDiagram bool) *Simulator {
	cores, components, tasks := convertToSim(archs, budgets, task_csv)

	var logFile *os.File

	if createLogFile {
		logFile, err := os.Create("sim.log")
		if err != nil {
			fmt.Printf("Received error when opening log file: %s\n", err.Error())
			os.Exit(3)
		}
		defer logFile.Close()
	}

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
	return &Simulator{
		coreExes:         coreExes,
		Tasks:            tasks,
		Components:       components,
		saveDemandSupply: saveDemandSupply,
		makeTimeDiagram:  makeTimeDiagram,
	}
}

func (sim *Simulator) Simulate() Result {

	var wg sync.WaitGroup

	for _, coreExe := range sim.coreExes {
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

	if sim.saveDemandSupply {
		// Save the demand and supply for each component
		for _, component := range sim.Components {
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
		}
	}

	result := Result{}
	result.Schedulable = true

	for _, coreExe := range sim.coreExes {
		core := coreExe.core
		result.Cores = append(result.Cores, CoreResult{
			ID:          core.id,
			Utilization: coreExe.utilization,
		})

		for _, componentExe := range coreExe.componentExes {
			component := componentExe.component
			result.Components = append(result.Components, ComponentResult{
				ID:     component.id,
				CoreID: core.id,
			})

			for _, task := range component.tasks {
				taskIsSchedulable := task.maxResponse != 0.0 && task.maxResponse <= task.period
				result.Schedulable = result.Schedulable && taskIsSchedulable
				result.Tasks = append(result.Tasks, TaskResult{
					Name:        task.taskName,
					ComponentID: component.id,
					CoreID:      core.id,
					AvgResponse: task.avgResponse,
					MaxResponse: task.maxResponse,
					Schedulable: taskIsSchedulable,
					Period:      task.period,
				})
			}
		}
		plotter.PlotSupplyDemand()
	}

	if sim.makeTimeDiagram {
		// Time diagram
		timeData := map[string]plotter.TaskData{}
		for _, task := range sim.Tasks {
			// The amount of times the task is started and stopped. Amount started and stopped should be equal
			amountOfPoints := len(task.executionsStart)

			var executions [][2]float64
			for i := range amountOfPoints {
				executionDuration := task.executionsStop[i] - task.executionsStart[i]
				if round(executionDuration) != round(0) {
					executions = append(executions, [2]float64{task.executionsStart[i], executionDuration})
				}
			}

			data := plotter.TaskData{
				Arrivals:   task.arrivals,
				Executions: executions,
				Color:      "mediumseagreen",
			}

			timeData[task.taskName] = data

		}
		utils.WriteToJSONFile("./results/timediagram/timedata.json", timeData)

	}
	return result
}
