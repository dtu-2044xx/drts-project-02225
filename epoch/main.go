package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/gocarina/gocsv"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/analyzer"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/utils"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/plotter"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/simulator"
)

func main() {
	config, err := LoadConfig("./config.yaml")
	if err != nil {
		log.Fatalf("Could not load config file due to %s\n", err.Error())
	}
	if !config.GeneralConfig.RunAnalyzer && !config.GeneralConfig.RunSimulator {
		log.Fatalf("The simulator or the analyzer should be run. Please set run_analyzer or run_simulator to true.")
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

	taskPathOutput := fmt.Sprintf("Test Case: %s", taskSpecPath)
	half_length := max(0, float64(65-len(taskPathOutput))/2)
	fmt.Printf("%s%s%s\n", strings.Repeat("-", int(math.Floor(half_length))), taskPathOutput, strings.Repeat("-", int(math.Ceil(half_length))))

	tasksFile, architectureFile, budgetsFile := utils.GetTaskSpecificationFiles(taskSpecPath)
	tasks_csv, archs_csv, budgets_csv, err := utils.ReadModels(tasksFile, architectureFile, budgetsFile)
	if err != nil {
		log.Fatalf("Could not load csv files due to %s\n", err.Error())
	}

	if config.GeneralConfig.RunAnalyzer {
		fmt.Printf("%sAnalyzer%s\n", strings.Repeat("-", 28), strings.Repeat("-", 29))
		analyzer := analyzer.NewAnalyzer(tasks_csv, archs_csv, budgets_csv, config.PlotterConfig.SupplyDemandAnalyzer)
		report := analyzer.Run()
		utils.WriteToJSONFile("./results/analyzer/report.json", report)
		if report.Schedulable {
			fmt.Println("Task specification was schedulable")
		} else {
			fmt.Println("Task specification was NOT schedulable")
		}

		var solution []*model.Solution
		for _, task := range report.Tasks {
			solution = append(solution, &model.Solution{
				TaskName:             task.Name,
				ComponentID:          task.ComponentID,
				TaskSchedulable:      task.Schedulable,
				ComponentSchedulable: task.ComponentSchedulable,
			})
		}
		solutionFile, err := os.Create("./results/analyzer/solution.csv")
		if err != nil {
			panic(err)
		}
		defer solutionFile.Close()

		err = gocsv.MarshalFile(&solution, solutionFile)
		if err != nil {
			panic(err)
		}
		fmt.Println("See results/analyzer/report.json and results/analyzer/solution.csv for more details")
	}

	var plotterWG sync.WaitGroup

	if config.GeneralConfig.RunSimulator {
		fmt.Printf("%sSimulator%s\n", strings.Repeat("-", 28), strings.Repeat("-", 28))
		givenWCETRandDist := simulator.Distribution(strings.ToLower(config.SimulatorConfig.WCETRandDistribution))
		if givenWCETRandDist != simulator.None && givenWCETRandDist != simulator.Normal && givenWCETRandDist != simulator.Poisson && givenWCETRandDist != simulator.Triangular && givenWCETRandDist != simulator.Uniform {
			log.Fatalf("The given random distribution: %s, is not valid\n", givenWCETRandDist)
		}
		simulator := simulator.NewSim(tasks_csv, archs_csv, budgets_csv, config.SimulatorConfig.GenerateLogFile, config.PlotterConfig.SupplyDemandSim, config.PlotterConfig.TimingDiagramSim, config.PlotterConfig.BoxplotSim, givenWCETRandDist, config.TimingdiagramConfig.Start, config.TimingdiagramConfig.End)
		report := simulator.Simulate()
		utils.WriteToJSONFile("./results/simulator/report.json", report)
		fmt.Printf("%-10s %10s %10s %10s\t %10s\n", "Tasks", "Avg", "Max", "Period", "Schedulable")
		fmt.Printf("%s\n", strings.Repeat("-", 65))

		sort.Slice(report.Tasks, func(i, j int) bool {
			return report.Tasks[i].Name < report.Tasks[j].Name
		})

		caseIsSchedulable := true
		for _, task := range report.Tasks {
			taskIsSchedulable := task.MaxResponse != 0.0 && task.MaxResponse <= task.Period
			fmt.Printf("%-10s %10.3f %10.3f %10.1f\t %-t\n", task.Name, task.AvgResponse, task.MaxResponse, task.Period, taskIsSchedulable)
			if !taskIsSchedulable {
				caseIsSchedulable = false
			}
		}
		fmt.Printf("Case is schedulable: %t\n", caseIsSchedulable)

		var solution []*model.Solution
		for _, task := range report.Tasks {
			solution = append(solution, &model.Solution{
				TaskName:             task.Name,
				ComponentID:          task.ComponentID,
				TaskSchedulable:      task.Schedulable,
				AvgResponseTime:      task.AvgResponse,
				MaxResponseTime:      task.MaxResponse,
				ComponentSchedulable: task.ComponentSchedulable,
			})
		}
		solutionFile, err := os.Create("./results/simulator/solution.csv")
		if err != nil {
			panic(err)
		}
		defer solutionFile.Close()

		err = gocsv.MarshalFile(&solution, solutionFile)
		if err != nil {
			panic(err)
		}
		fmt.Println("See results/simulator/report.json and results/simulator/solution.csv for more details")

		if config.PlotterConfig.TimingDiagramSim {
			fmt.Println("Making time diagram...")
			plotterWG.Add(1)
			go plotter.PlotTimeDiagram(&plotterWG, config.TimingdiagramConfig.Width)
		}

		if config.PlotterConfig.BoxplotSim {
			fmt.Println("Making box plot...")
			plotterWG.Add(1)
			go plotter.PlotBoxplot(&plotterWG)
		}
	}

	if (config.PlotterConfig.SupplyDemandAnalyzer && config.GeneralConfig.RunAnalyzer) || (config.PlotterConfig.SupplyDemandSim && config.GeneralConfig.RunSimulator) {
		fmt.Printf("%s\n", strings.Repeat("-", 65))
		fmt.Println("Making Supply & Demand...")
		plotterWG.Add(1)
		go plotter.PlotSupplyDemand(&plotterWG)
	}

	plotterWG.Wait()

	fmt.Printf("%s\n", strings.Repeat("-", 65))
}
