package simulator

import (
	"fmt"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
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
	result := Report{}
	result.Schedulable = true

	for _, coreSimUnit := range coreSimUnits {
		core := coreSimUnit.core
		result.Cores = append(result.Cores, &CoreReport{
			ID:          core.id,
			Utilization: coreSimUnit.core.utilization,
		})

		for _, componentSimUnit := range coreSimUnit.componentSimUnits {
			component := componentSimUnit.component
			componentSchedulable := true
			for _, task := range component.tasks {
				taskIsSchedulable := task.maxResponse != 0.0 && task.maxResponse <= task.period
				result.Schedulable = result.Schedulable && taskIsSchedulable
				componentSchedulable = componentSchedulable && taskIsSchedulable
				result.Tasks = append(result.Tasks, &TaskReport{
					Name:        task.taskName,
					ComponentID: component.id,
					CoreID:      core.id,
					AvgResponse: task.avgResponse,
					MaxResponse: task.maxResponse,
					Schedulable: taskIsSchedulable,
					Period:      task.period,
				})
			}
			for _, task := range result.Tasks {
				task.ComponentSchedulable = componentSchedulable
			}
			result.Components = append(result.Components, &ComponentReport{
				ID:          component.id,
				CoreID:      core.id,
				Schedulable: componentSchedulable,
			})
		}
	}
	return result
}

func generateSupplyDemandJSON(components []*Component) {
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
	}
}

func generateTimeDiagramJSON(tasks []*Task) {
	// Time diagram
	// timeData := map[string]TaskData{}
	timeData := map[string]map[string]TaskData{}

	for _, task := range tasks {

		// The amount of times the task is started and stopped. Amount started and stopped should be equal
		amountOfPoints := len(task.executionsStart)

		var executions [][2]float64
		for i := range amountOfPoints {
			executionDuration := task.executionsStop[i] - task.executionsStart[i]
			if round(executionDuration) != round(0) {
				executions = append(executions, [2]float64{task.executionsStart[i], executionDuration})
			}
		}

		data := TaskData{
			Arrivals:   task.arrivals,
			Executions: executions,
			Color:      "mediumseagreen",
		}

		if _, ok := timeData[task.component.core.id]; !ok {
			timeData[task.component.core.id] = make(map[string]TaskData)
		}
		timeData[task.component.core.id][task.taskName] = data
	}

	for key, val := range timeData {

		utils.WriteToJSONFile("./results/timediagram/"+key+".json", val)
	}
}

func generateBoxplotJSON(tasks []*Task) {
	boxplotData := []BoxData{}
	for _, task := range tasks {
		boxplotData = append(boxplotData, BoxData{Name: task.taskName, ResponseTimes: task.allResponses})
	}

	utils.WriteToJSONFile("./results/boxplot/boxplotData.json", boxplotData)
}
