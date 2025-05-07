package analyzer

import (
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

type Scheduler string

const (
	EDF Scheduler = "EDF"
	RM  Scheduler = "RM"
)

type SBFFunction string

const (
	BDR SBFFunction = "BDR"
	PRM SBFFunction = "PRM"
)

type Core struct {
	id          string
	speedFactor float64
	scheduler   Scheduler
	components  []*Component
	schedulable bool
}

type Component struct {
	id          string
	core        *Core
	scheduler   Scheduler
	budget      float64
	period      float64
	priority    int
	tasks       []*Task
	alpha       float64
	delta       float64
	supply      []model.SDPoint
	demand      []model.SDPoint
	schedulable bool
}

type Task struct {
	id          string
	wcet        float64
	component   *Component
	priority    int
	period      float64
	schedulable bool
}

type TaskResult struct {
	Name                 string `json:"name"`
	ComponentID          string `json:"componentID"`
	CoreID               string `json:"coreID"`
	Schedulable          bool   `json:"schedulable"`
	ComponentSchedulable bool   `json:"componentScheduable"`
}

type ComponentResult struct {
	ID          string  `json:"id"`
	CoreID      string  `json:"coreID"`
	Schedulable bool    `json:"schedulable"`
	Alpha       float64 `json:"alpha"`
	Delta       float64 `json:"delta"`
}

type CoreResult struct {
	ID          string `json:"id"`
	Schedulable bool   `json:"schedulable"`
}

type Result struct {
	Schedulable bool              `json:"schedulable"`
	Tasks       []TaskResult      `json:"tasks"`
	Components  []ComponentResult `json:"components"`
	Cores       []CoreResult      `json:"cores"`
}

func convertToAlpha(budget float64, period float64, speedFactor float64) float64 {
	return (budget * speedFactor) / period
}

func convertToDelta(budget float64, period float64) float64 {
	return 2 * (period - budget)
}

func convertToAnalyzer(arcs []*model.Architecture, budgets []*model.Budget, tasks []*model.Task) ([]*Core, []*Component, []*Task) {

	coreMap := make(map[string]*Core, len(arcs))
	componentMap := make(map[string]*Component, len(budgets))
	taskMap := make(map[string]*Task, len(tasks))

	for _, arc := range arcs {
		core := Core{
			speedFactor: arc.SpeedFactor,
			scheduler:   Scheduler(arc.Scheduler),
			id:          arc.CoreID,
			schedulable: true,
		}

		coreMap[arc.CoreID] = &core
	}

	for _, budget := range budgets {

		component := Component{
			id:          budget.ComponentID,
			core:        coreMap[budget.CoreID],
			scheduler:   Scheduler(budget.Scheduler),
			budget:      budget.Budget,
			period:      budget.Period,
			priority:    budget.Priority,
			alpha:       convertToAlpha(budget.Budget, budget.Period, coreMap[budget.CoreID].speedFactor),
			delta:       convertToDelta(budget.Budget, budget.Period),
			schedulable: true,
		}

		core := component.core
		core.components = append(core.components, &component)

		componentMap[budget.ComponentID] = &component
	}

	for _, task := range tasks {

		component := componentMap[task.ComponentID]

		t := Task{
			id:          task.Name,
			wcet:        task.WCET,
			component:   component,
			priority:    task.Priority,
			period:      task.Period,
			schedulable: true,
		}
		component.tasks = append(component.tasks, &t)

		taskMap[task.Name] = &t
	}

	var cores []*Core
	for _, v := range coreMap {
		cores = append(cores, v)
	}

	var components []*Component
	for _, v := range componentMap {
		components = append(components, v)
	}

	var t []*Task
	for _, v := range taskMap {
		t = append(t, v)
	}

	return cores, components, t

}
