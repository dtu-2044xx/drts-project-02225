package main

import (
	"fmt"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func main() {
	tasks, _ := utils.ReadTasks("task-specifications/exercise-TC1")

	rta := NewRTA(tasks)

	fmt.Printf("%+v\n", rta.Run())
}
