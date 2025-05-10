package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/gocarina/gocsv"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/analyzer"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/plotter"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/simulator"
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

	var solution []*model.Solution

	if config.GeneralConfig.RunAnalyzer {

		givenSBFFunc := analyzer.SBFFunction(strings.ToUpper(config.AnalyzerConfig.SBFFunction))
		if givenSBFFunc != analyzer.BDR && givenSBFFunc != analyzer.PRM {
			log.Fatalf("The given SBF function: %s, is not valid\n", givenSBFFunc)
		}
		analyzer := analyzer.NewAnalyzer(tasks_csv, archs_csv, budgets_csv, givenSBFFunc, config.PlotterConfig.SupplyDemandAnalyzer)
		result := analyzer.Run()
		utils.WriteToJSONFile("./results/analyzer/report.json", result)
		fmt.Printf("%sAnalyzer%s\n", strings.Repeat("-", 28), strings.Repeat("-", 29))
		if result.Schedulable {
			fmt.Println("Task specification was scheduable")
		} else {
			fmt.Println("Task specification was NOT scheduable")
		}
		fmt.Println("See results/analyzer/report.json for more details")

		for _, task := range result.Tasks {
			solution = append(solution, &model.Solution{
				TaskName:             task.Name,
				ComponentID:          task.ComponentID,
				TaskSchedulable:      task.Schedulable,
				ComponentSchedulable: task.ComponentSchedulable,
			})
		}
	}

	if config.GeneralConfig.RunSimulator {
		givenWCETRandDist := simulator.Distribution(strings.ToLower(config.SimulatorConfig.WCETRandDistribution))
		if givenWCETRandDist != simulator.None && givenWCETRandDist != simulator.Normal && givenWCETRandDist != simulator.Poisson && givenWCETRandDist != simulator.Triangular && givenWCETRandDist != simulator.Uniform {
			log.Fatalf("The given random distribution: %s, is not valid\n", givenWCETRandDist)
		}
		simulator := simulator.NewSim(tasks_csv, archs_csv, budgets_csv, config.SimulatorConfig.GenerateLogFile, config.PlotterConfig.SupplyDemandSim, config.PlotterConfig.TimingDiagramSim, config.PlotterConfig.BoxplotSim, givenWCETRandDist)
		result := simulator.Simulate()
		utils.WriteToJSONFile("./results/simulator/report.json", result)
		fmt.Printf("%sSimulator%s\n", strings.Repeat("-", 28), strings.Repeat("-", 28))
		fmt.Printf("%-10s %10s %10s %10s\t %10s\n", "Tasks", "Avg", "Max", "Period", "Schedulable")
		fmt.Printf("%s\n", strings.Repeat("-", 65))

		sort.Slice(result.Tasks, func(i, j int) bool {
			return result.Tasks[i].Name < result.Tasks[j].Name
		})

		caseIsSchedulable := true
		for _, task := range result.Tasks {
			taskIsSchedulable := task.MaxResponse != 0.0 && task.MaxResponse <= task.Period
			fmt.Printf("%-10s %10.3f %10.3f %10.1f\t %-t\n", task.Name, task.AvgResponse, task.MaxResponse, task.Period, taskIsSchedulable)
			if !taskIsSchedulable {
				caseIsSchedulable = false
			}

			if config.GeneralConfig.RunAnalyzer {
				for _, sol := range solution {
					if sol.TaskName == task.Name {
						sol.MaxResponseTime = task.MaxResponse
						sol.AvgResponseTime = task.AvgResponse
					}
				}
			}
		}
		fmt.Printf("Case is schedulable: %t\n", caseIsSchedulable)
		fmt.Println("See results/simulator/report.json for more details")
	}

	if config.PlotterConfig.TimingDiagramSim {
		plotter.PlotTimeDiagram()
	}

	if config.PlotterConfig.BoxplotSim {
		plotter.PlotBoxplot()
	}

	if config.PlotterConfig.SupplyDemandAnalyzer || config.PlotterConfig.SupplyDemandSim {
		plotter.PlotSupplyDemand()
	}

	fmt.Printf("%s\n", strings.Repeat("-", 65))
	if config.GeneralConfig.RunAnalyzer && config.GeneralConfig.RunSimulator {
		solutionFile, err := os.Create("./results/solution.csv")
		if err != nil {
			panic(err)
		}
		defer solutionFile.Close()

		err = gocsv.MarshalFile(&solution, solutionFile)
		if err != nil {
			panic(err)
		}
		fmt.Println("Solution.csv has been put in the results folder")
	} else {
		fmt.Println("Solution.csv is only created if both the Analyzer and Simulator is used")
	}

	if config.GeneralConfig.RunAnalyzer || config.GeneralConfig.RunSimulator {
		fmt.Printf("%s\n", strings.Repeat("-", 65))
	}
}
