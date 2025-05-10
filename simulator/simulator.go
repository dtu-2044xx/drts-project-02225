package simulator

import (
	"container/heap"
	"fmt"
	"os"
	"sync"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/plotter"
)

type Simulator struct {
	coreSimUnits     []*SimUnit
	Tasks            []*Task
	Components       []*Component
	saveDemandSupply bool
	makeTimeDiagram  bool
}

func NewSim(task_csv []*model.Task, archs []*model.Architecture, budgets []*model.Budget, createLogFile, saveDemandSupply bool, makeTimeDiagram bool, distribution Distribution) *Simulator {
	cores, components, tasks := convertToSim(archs, budgets, task_csv)

	var logFile *os.File

	if createLogFile {
		var err error
		logFile, err = os.Create("sim.log")
		if err != nil {
			fmt.Printf("Received error when opening log file: %s\n", err.Error())
			os.Exit(3)
		}
	}

	var coreSimUnits []*SimUnit

	for _, core := range cores {
		eq := make(PriorityQueueEvent, 0)
		heap.Init(&eq)

		coreSimUnit := &SimUnit{
			core:              core,
			component:         nil,
			currentJob:        nil,
			currentTime:       0.0,
			componentSimUnits: []*SimUnit{},
			eq:                &eq,
			logging:           *NewLogger(core.id, logFile),
			currentEv:         nil,
			distribution:      distribution,
		}

		coreSimUnits = append(coreSimUnits, coreSimUnit)

		for _, component := range core.components {
			eq2 := make(PriorityQueueEvent, 0)
			heap.Init(&eq2)
			coreSimUnit.componentSimUnits = append(coreSimUnit.componentSimUnits, &SimUnit{
				component:         component,
				currentJob:        nil,
				currentTime:       0.0,
				eq:                &eq2,
				logging:           *NewLogger(component.id, logFile),
				core:              nil,
				componentSimUnits: nil,
				currentEv:         nil,
				distribution:      distribution,
			})
		}
	}

	for _, coreSimUnit := range coreSimUnits {
		for _, componentSimUnit := range coreSimUnit.componentSimUnits {
			job := &Job{
				executionTime:    componentSimUnit.component.budget,
				arrivalTime:      0.0,
				deadline:         componentSimUnit.component.period,
				task:             nil,
				component:        componentSimUnit.component,
				completedEv:      nil,
				componentSimUnit: componentSimUnit,
			}

			event := &Event{
				job:       job,
				time:      job.arrivalTime,
				eventType: ARRIVAL,
			}

			heap.Push(coreSimUnit.eq, event)

			for _, task := range componentSimUnit.component.tasks {
				job := &Job{
					executionTime:    task.wcet,
					arrivalTime:      0.0,
					deadline:         task.period,
					task:             task,
					component:        nil,
					completedEv:      nil,
					componentSimUnit: nil,
				}

				event := &Event{
					job:       job,
					time:      job.arrivalTime,
					eventType: ARRIVAL,
				}

				heap.Push(componentSimUnit.eq, event)
			}
		}
	}
	return &Simulator{
		coreSimUnits:     coreSimUnits,
		Tasks:            tasks,
		Components:       components,
		saveDemandSupply: saveDemandSupply,
		makeTimeDiagram:  makeTimeDiagram,
	}
}

func (sim *Simulator) Simulate() Report {

	var wg sync.WaitGroup

	for _, coreSimUnit := range sim.coreSimUnits {
		var listOfPeriods []int
		for _, componentSimUnit := range coreSimUnit.componentSimUnits {
			listOfPeriods = append(listOfPeriods, int(componentSimUnit.component.period))
			for _, task := range componentSimUnit.component.tasks {
				listOfPeriods = append(listOfPeriods, int(task.period))
			}
		}
		hyperperiod := float64(utils.LcmOfList(listOfPeriods))

		wg.Add(1)
		go func(ce *SimUnit) {
			defer wg.Done()
			ce.Run(false, coreSimUnit.currentTime, hyperperiod)
		}(coreSimUnit)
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

	result := Report{}
	result.Schedulable = true

	for _, coreSimUnit := range sim.coreSimUnits {
		core := coreSimUnit.core
		result.Cores = append(result.Cores, CoreReport{
			ID:          core.id,
			Utilization: coreSimUnit.core.utilization,
		})

		for _, componentSimUnit := range coreSimUnit.componentSimUnits {
			component := componentSimUnit.component
			result.Components = append(result.Components, ComponentReport{
				ID:     component.id,
				CoreID: core.id,
			})

			for _, task := range component.tasks {
				taskIsSchedulable := task.maxResponse != 0.0 && task.maxResponse <= task.period
				result.Schedulable = result.Schedulable && taskIsSchedulable
				result.Tasks = append(result.Tasks, TaskReport{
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
	sim.coreSimUnits[0].logging.Close()
	return result
}
