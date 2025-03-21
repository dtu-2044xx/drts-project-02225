package main

import (
	"fmt"
	"os"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func main() {
	// Check if at least 1 argument was given, besides the program's name
	if len(os.Args) < 2 {
		fmt.Println("Please provide a path to a csv file containing the taskset")
		fmt.Println("rta <path to csv file>")
		os.Exit(1)
	}

	// Use the first argument as a path to the taskset file
	tasks, err := utils.ReadTasks(os.Args[1])
	if err != nil {
		fmt.Printf("Received error: %s\n", err.Error())
		os.Exit(2)
	}
	rta := NewRTA(tasks)

	fmt.Printf("%+v\n", rta.Run())
}
