package simulator

import (
	"fmt"
	"sync"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/utils"
)

type TaskReport struct {
	Name                 string  `json:"name"`
	ComponentID          string  `json:"componentID"`
	CoreID               string  `json:"coreID"`
	AvgResponse          float64 `json:"avgResponse"`
	MaxResponse          float64 `json:"maxResponse"`
	Schedulable          bool    `json:"schedulable"`
	Period               float64 `json:"period"`
	ComponentSchedulable bool    `json:"componentSchedulable"`
}

type ComponentReport struct {
	ID          string `json:"id"`
	CoreID      string `json:"coreID"`
	Schedulable bool   `json:"schedulable"`
}

type CoreReport struct {
	ID          string  `json:"id"`
	Utilization float64 `json:"utilization"`
}

type Report struct {
	Schedulable bool               `json:"schedulable"`
	Tasks       []*TaskReport      `json:"tasks"`
	Components  []*ComponentReport `json:"components"`
	Cores       []*CoreReport      `json:"cores"`
}

type TaskData struct {
	Arrivals   []float64    `json:"arrivals"`
	Executions [][2]float64 `json:"executions"`
	Color      string       `json:"color"`
}

type BoxData struct {
	Name          string    `json:"name"`
	ResponseTimes []float64 `json:"response_times"`
}

func generateReport(coreSimUnits []*SimUnit) Report {
	report := Report{}
	report.Schedulable = true

	for _, coreSimUnit := range coreSimUnits {
		core := coreSimUnit.core
		report.Cores = append(report.Cores, &CoreReport{
			ID:          core.id,
			Utilization: coreSimUnit.core.utilization,
		})

		for _, componentSimUnit := range coreSimUnit.componentSimUnits {
			component := componentSimUnit.component
			componentSchedulable := true
			for _, task := range component.tasks {
				taskIsSchedulable := task.maxResponse != 0.0 && task.maxResponse <= task.period
				report.Schedulable = report.Schedulable && taskIsSchedulable
				componentSchedulable = componentSchedulable && taskIsSchedulable
				report.Tasks = append(report.Tasks, &TaskReport{
					Name:        task.taskName,
					ComponentID: component.id,
					CoreID:      core.id,
					AvgResponse: task.avgResponse,
					MaxResponse: task.maxResponse,
					Schedulable: taskIsSchedulable,
					Period:      task.period,
				})
			}
			for _, task := range report.Tasks {
				task.ComponentSchedulable = componentSchedulable
			}
			report.Components = append(report.Components, &ComponentReport{
				ID:          component.id,
				CoreID:      core.id,
				Schedulable: componentSchedulable,
			})
		}
	}
	return report
}

func generateSupplyDemandJSON(components []*Component) {

	// Save the demand and supply for each component
	var wg sync.WaitGroup
	for _, component := range components {
		wg.Add(2)

		go func(id string, demand *[]model.SDPoint) {
			defer wg.Done()
			demandPath := fmt.Sprintf("./results/simulator-data/supply-demand/%s/demand.json", id)
			if err := utils.WriteToJSONFile(demandPath, demand); err != nil {
				panic(err)
			}
		}(component.id, &component.demand)
		go func(id string, supply *[]model.SDPoint) {
			defer wg.Done()
			supplyPath := fmt.Sprintf("./results/simulator-data/supply-demand/%s/supply.json", id)
			if err := utils.WriteToJSONFile(supplyPath, supply); err != nil {
				panic(err)
			}
		}(component.id, &component.supply)
	}
	wg.Wait()

}

func generateTimeDiagramJSON(tasks []*Task, startRange float64, endRange float64) {

	// Time diagram
	timeData := map[string]map[string]TaskData{}

	for _, task := range tasks {

		// The amount of times the task is started and stopped. Amount started and stopped should be equal
		amountOfPoints := len(task.executionsStart)

		var executions [][2]float64
		for i := range amountOfPoints {
			if task.executionsStart[i] >= startRange && task.executionsStop[i] <= endRange {
				executionDuration := task.executionsStop[i] - task.executionsStart[i]
				if round(executionDuration) != round(0) {
					executions = append(executions, [2]float64{task.executionsStart[i], executionDuration})
				}
			}
		}

		var arrivals []float64
		for _, arr := range task.arrivals {
			if arr > startRange && arr <= endRange {
				arrivals = append(arrivals, arr)
			}
		}

		if executions == nil {
			continue
		}

		data := TaskData{
			Arrivals:   arrivals,
			Executions: executions,
			Color:      "mediumseagreen",
		}

		if _, ok := timeData[task.component.core.id]; !ok {
			timeData[task.component.core.id] = make(map[string]TaskData)
		}
		timeData[task.component.core.id][task.taskName] = data
	}

	var wg sync.WaitGroup
	for key, val := range timeData {
		wg.Add(1)
		go func(name string, data *map[string]TaskData) {
			defer wg.Done()
			utils.WriteToJSONFile("./results/simulator-data/timing-diagram/"+name+".json", data)
		}(key, &val)
	}
	wg.Wait()
}

func generateBoxplotJSON(tasks []*Task) {
	boxplotData := make(map[*Core][]BoxData)
	for _, task := range tasks {
		boxplotData[task.component.core] = append(boxplotData[task.component.core], BoxData{Name: task.taskName, ResponseTimes: task.allResponses})
	}
	for key, val := range boxplotData {
		utils.WriteToJSONFile("./results/simulator-data/boxplot/"+key.id+".json", val)
	}
}
