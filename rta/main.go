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

	rta := NewRTA(tasks_csv, archs_csv, budgets_csv)

	fmt.Printf("%v\n", rta.Run())

}
