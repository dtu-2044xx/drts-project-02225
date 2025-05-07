package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/analyzer"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func main() {
	config, err := LoadConfig("./config.yaml")
	if err != nil {
		log.Fatalf("Could not load config file due to %s\n", err.Error())
	}

	if len(os.Args) < 2 && config.GeneralConfig.TaskSpecPath == "" {
		log.Fatalf("No path to a task specification was given\n")
	}
	var taskSpecPath string
	if len(os.Args) == 2 {
		taskSpecPath = os.Args[1]
	} else {
		taskSpecPath = config.GeneralConfig.TaskSpecPath
	}

	tasksFile, architectureFile, budgetsFile := utils.GetTaskSpecificationFiles(taskSpecPath)
	tasks_csv, archs_csv, budgets_csv, err := utils.ReadModels(tasksFile, architectureFile, budgetsFile)
	if err != nil {
		log.Fatalf("Could not load csv files due to %s\n", err.Error())
	}

	if config.GeneralConfig.RunAnalyzer {

		givenSBFFunc := analyzer.SBFFunction(strings.ToUpper(config.AnalyzerConfig.SBFFunction))
		if givenSBFFunc != analyzer.BDR && givenSBFFunc != analyzer.PRM {
			log.Fatalf("The given SBF function: %s, is not valid\n", givenSBFFunc)
		}
		analyzer := analyzer.NewAnalyzer(tasks_csv, archs_csv, budgets_csv, givenSBFFunc, config.PlotterConfig.SupplyDemandAnalyzer)
		result := analyzer.Run()
		utils.WriteToJSONFile("./results/analyzer/result.json", result)
		if result.Schedulable {
			fmt.Println("Task specification was scheduable")
		} else {
			fmt.Println("Task specification was NOT scheduable")
		}
		fmt.Println("See result/analyzer/result.json for more details")

	}
}
