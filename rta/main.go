package main

import (
	"fmt"
	"os"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

const (
	FLOATREMOVALFACTOR float64 = 1000000.0
)

func main() {

	tasksFile, architectureFile, budgetsFile := utils.GetTaskSpecificationFiles()

	// Use the first argument as a path to the taskset file
	tasks, archs, budgets, err := utils.ReadModels(tasksFile, architectureFile, budgetsFile)
	if err != nil {
		fmt.Printf("Received error: %s\n", err.Error())
		os.Exit(2)
	}

	for _, core := range archs {
		for _, component := range budgets {
			component.BudgetInt = int(component.Budget * FLOATREMOVALFACTOR)
			component.PeriodInt = int(component.Period * FLOATREMOVALFACTOR)

			for _, task := range tasks {
				if component.CoreID == core.CoreID && task.ComponentID == component.ComponentID {
					task.PeriodInt = int(task.Period * FLOATREMOVALFACTOR)
					task.WCETInt = int(task.WCET * FLOATREMOVALFACTOR / core.SpeedFactor)
				}
			}
		}
	}

	rta := NewRTA(tasks, archs, budgets)

	fmt.Printf("%v\n", rta.Run())
}
