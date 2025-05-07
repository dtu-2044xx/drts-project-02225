package main

import (
	"fmt"
	"os"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func main() {

	tasksFile, architectureFile, budgetsFile := utils.GetTaskSpecificationFiles("")

	// Use the first argument as a path to the taskset file
	tasks_csv, archs_csv, budgets_csv, err := utils.ReadModels(tasksFile, architectureFile, budgetsFile)
	if err != nil {
		fmt.Printf("Received error: %s\n", err.Error())
		os.Exit(2)
	}

	analyzer := NewAnalyzer(tasks_csv, archs_csv, budgets_csv)

	fmt.Printf("%v\n", analyzer.Run())

	// Save the demand and supply for each component
	for _, core := range analyzer.cores {
		for _, component := range core.components {
			// Create demand file
			path := fmt.Sprintf("./results/analyzer/%s/demand.json", component.id)
			err := utils.WriteToJSONFile(path, component.demand)
			if err != nil {
				panic(err)
			}
			// Create supply file
			path = fmt.Sprintf("./results/analyzer/%s/supply.json", component.id)
			err = utils.WriteToJSONFile(path, component.supply)
			if err != nil {
				panic(err)
			}
		}
	}
}
