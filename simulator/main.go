package main

import (
	"flag"
	"fmt"
	"os"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/plotter"
)

func main() {
	// Define a map to convert string input to DistributionType
	distributionMap := map[string]DistributionType{
		"uniform": Uniform,
		"poisson": Poisson,
	}

	// Defining flags
	iterationsPtr := flag.Int("iterations", 2, "The amount of hyperperiods each run will do. Default is 2 (integer)")
	useWorstCasePtr := flag.Bool("useWorstCase", false, "Whether to always use a task's WCET for jobs. Default is false (boolean)")
	deterministicPtr := flag.Bool("deterministic", false, "Whether the RNG should be deterministic. Default is false (boolean)")
	runsPtr := flag.Uint("runs", 3, "Amount of runs to perform on the given taskset. Default is 3 (integer)")
	distributionPtr := flag.String("distribution", "poisson", "Distribution type for execution time (uniform or poisson). Default is poisson")
	flag.Parse()

	// Check if at least 1 argument was given
	if len(flag.Args()) < 1 {
		fmt.Println("Please provide a path to a csv file containing the taskset")
		fmt.Println("simulator <path to csv file>")
		os.Exit(1)
	}

	// Use the first argument as a path to the taskset file
	tasks, err := utils.ReadTasks(flag.Arg(0))
	if err != nil {
		fmt.Printf("Received error: %s\n", err.Error())
		os.Exit(2)
	}

	// Use the second argument as the path to the result file (this is optional)
	resultFilePath := flag.Arg(1)
	if resultFilePath == "" {
		resultFilePath = "result.csv"
	}
	os.Remove(resultFilePath)

	// Parse the distribution type
	distribution, ok := distributionMap[*distributionPtr]
	if !ok {
		fmt.Println("Invalid distribution type. Valid options are: uniform or poisson")
		os.Exit(1)
	}

	// Create and run the simulator
	sim := NewSimulator(*iterationsPtr, tasks, *useWorstCasePtr, *deterministicPtr, distribution, *runsPtr)
	sim.Run()

	plotter := plotter.NewPlotter(sim.GetResult(), "graphs/")
	plotter.BarChart("BarChart")
	plotter.Boxplot("Boxplot")

	// Collect and print results
	result := []model.ResponseTimeRes{}
	fmt.Println("Task \tWCRT\tDeadline miss")
	for _, t := range sim.GetTasks() {
		fmt.Printf("%s\t%d\t%t\n", t.Name, t.WCRT, t.WCRT > t.Deadline)
		result = append(result, model.ResponseTimeRes{Name: t.Name, WCRT: t.WCRT})
	}

	//Write results to file
	err = utils.WriteResponseTimeRes(resultFilePath, sim.GetResult())
	if err != nil {
		fmt.Printf("Received error: %s\n", err.Error())
		os.Exit(3)
	}
}
