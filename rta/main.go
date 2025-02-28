package main

import (
	"fmt"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

func main() {
	tasks := []model.Task{
		{
			Name:     "T1",
			WCET:     1,
			BCET:     0,
			Period:   6,
			Deadline: 6,
			Priority: 1,
		},
		{
			Name:     "T2",
			WCET:     4,
			BCET:     3,
			Period:   60,
			Deadline: 60,
			Priority: 3,
		},
		{
			Name:     "T3",
			WCET:     1,
			BCET:     1,
			Period:   10,
			Deadline: 10,
			Priority: 2,
		},
	}

	rta := NewRTA(tasks)

	fmt.Printf("%+v\n", rta.Run())
}
