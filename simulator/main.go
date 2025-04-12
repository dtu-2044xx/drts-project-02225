package main

import (
	"container/heap"
	"fmt"
	"os"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/logging"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func main() {
	// Check if at least 1 argument was given, besides the program's name
	if len(os.Args) < 4 {
		fmt.Println("Please provide a path to a csv file containing the taskset")
		fmt.Println("rta <path to csv file>")
		os.Exit(1)
	}

	// Use the first argument as a path to the taskset file
	task_csv, archs, budgets, err := utils.ReadModels(os.Args[1], os.Args[2], os.Args[3])
	if err != nil {
		fmt.Printf("Received error when reading CSV files: %s\n", err.Error())
		os.Exit(2)
	}

	logFile, err := os.OpenFile("sim.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("Received error when opening log file: %s\n", err.Error())
		os.Exit(3)
	}
	defer logFile.Close()

	cores, _, _ := convertToSim(archs, budgets, task_csv)

	var coreExes []*CoreExe

	for _, core := range cores {
		eq := make(PriorityQueueEvent, 0)
		heap.Init(&eq)
		jq := make(PriorityQueueRM, 0)
		heap.Init(&jq)

		coreExe := &CoreExe{
			core:          core,
			currentJob:    nil,
			lastStartTime: 0.0,
			currentTime:   0.0,
			componentExes: []*ComponentExe{},
			eq:            &eq,
			jq:            &jq,
			logging:       *logging.NewLogger("Core", logFile),
		}

		coreExes = append(coreExes, coreExe)

		eq = make(PriorityQueueEvent, 0)
		heap.Init(&eq)
		jq = make(PriorityQueueRM, 0)
		heap.Init(&jq)

		for _, component := range core.components {
			coreExe.componentExes = append(coreExe.componentExes, &ComponentExe{
				component:     component,
				currentJob:    nil,
				lastStartTime: 0.0,
				currentTime:   0.0,
				eq:            &eq,
				jq:            &jq,
				logging:       *logging.NewLogger("Component", logFile),
			})
		}
	}

	for _, coreExe := range coreExes {
		coreExe.Run(100000)
	}
}
