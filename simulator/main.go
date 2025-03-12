package main

import (
	"flag"
	"fmt"
	"os"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func main() {
	// Defining flags
	iterationsPtr := flag.Int("iterations", 100, "The amount of iterations each run has")
	useWorstCasePtr := flag.Bool("useWorstCase", false, "Whether to always use a task's WCET for jobs")
	deterministicPtr := flag.Bool("deterministic", false, "Whether the RNG should be deterministic (used for testing purposes)")
	runsPtr := flag.Uint("runs", 3, "Amount of runs to perform on the given taskset")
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

	sim := NewSimulator(*iterationsPtr, tasks, *useWorstCasePtr, *deterministicPtr, *runsPtr)
	sim.Run()

	for _, t := range sim.GetTasks() {
		fmt.Printf("%+v\n", t)
	}
}
