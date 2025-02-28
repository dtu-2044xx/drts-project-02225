package main

import (
	"fmt"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func main() {
	tasks := utils.ReadTasks("./task-specifications/exercise-TC1")
	sim := NewSimulator(60, tasks, false)

	sim.Run()

	for _, t := range sim.GetTasks() {
		fmt.Printf("%+v\n", t)
	}
}
