package simulator

import (
	"container/heap"
	"fmt"
	"os"
	"sync"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/utils"
)

type Simulator struct {
	coreSimUnits       []*SimUnit
	Tasks              []*Task
	Components         []*Component
	saveDemandSupply   bool
	makeTimeDiagram    bool
	makeBoxplot        bool
	timingdiagramStart float64
	timingdiagramEnd   float64
}

func NewSim(task_csv []*model.Task, archs []*model.Architecture, budgets []*model.Budget, createLogFile, saveDemandSupply bool, makeTimeDiagram bool, makeBoxplot bool, distribution Distribution, timingdiagramStart float64, timingdiagramEnd float64) *Simulator {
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
		coreSimUnits:       coreSimUnits,
		Tasks:              tasks,
		Components:         components,
		saveDemandSupply:   saveDemandSupply,
		makeTimeDiagram:    makeTimeDiagram,
		makeBoxplot:        makeBoxplot,
		timingdiagramStart: timingdiagramStart,
		timingdiagramEnd:   timingdiagramEnd,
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

	for _, component := range sim.Components {
		component.calculateDemandForComponent(component.core.hyperperiod)
	}

	if sim.saveDemandSupply {
		generateSupplyDemandJSON(sim.Components)
	}

	if sim.makeTimeDiagram {
		generateTimeDiagramJSON(sim.Tasks, sim.timingdiagramStart, sim.timingdiagramEnd)
	}

	if sim.makeBoxplot {
		generateBoxplotJSON(sim.Tasks)
	}

	// Close the IO connection to the logfile
	sim.coreSimUnits[0].logging.Close()

	return generateReport(sim.coreSimUnits)
}
