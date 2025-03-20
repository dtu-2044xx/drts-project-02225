package main

import (
	"flag"
	"fmt"
	"os"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/plotter"
)

func main() {
	// Define a map to convert string input to DistributionType
	distributionMap := map[string]DistributionType{
		"uniform":     Uniform,
		"poisson":     Poisson,
		"exponential": Exponential,
		"normal":      Normal,
	}

	// Defining flags
	iterationsPtr := flag.Int("iterations", 2, "The amount of iterations each run has")
	useWorstCasePtr := flag.Bool("useWorstCase", false, "Whether to always use a task's WCET for jobs")
	deterministicPtr := flag.Bool("deterministic", false, "Whether the RNG should be deterministic (used for testing purposes)")
	runsPtr := flag.Uint("runs", 3, "Amount of runs to perform on the given taskset")
	distributionPtr := flag.String("distribution", "uniform", "Distribution type for execution time (uniform, poisson, exponential, normal)")
	flag.Parse()

	// Check if at least 1 argument was given
	if len(flag.Args()) < 1 {
		fmt.Println("Please provide a path to a csv file containing the taskset")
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
		fmt.Println("Invalid distribution type. Valid options are: uniform, poisson, exponential, normal")
		os.Exit(1)
	}

	// Create and run the simulator
	sim := NewSimulator(*iterationsPtr, tasks, *useWorstCasePtr, *deterministicPtr, distribution, *runsPtr)
	sim.Run()

	plotter := plotter.NewPlotter(sim.GetResult(), "graphs/")
	plotter.BarChart("BarChart")
	plotter.Boxplot("Boxplot")

	// Collect and print results
	for _, t := range sim.GetTasks() {
		fmt.Printf("%+v\n", t)
	}

	//Write results to file
	err = utils.WriteResponseTimeRes(resultFilePath, sim.GetResult())
	if err != nil {
		fmt.Printf("Received error: %s\n", err.Error())
		os.Exit(3)
	}
}
