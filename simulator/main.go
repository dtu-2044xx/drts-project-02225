package main

import (
	"fmt"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

func main() {
	sim := Simulator{
		N:           60,
		CurrentTime: 0,
		Tasks: []*Task{
			{
				Task: model.Task{
					Name:     "T1",
					WCET:     1,
					BCET:     0,
					Period:   6,
					Deadline: 6,
					Priority: 1,
				},
				WCRT: 0,
			},
			{
				Task: model.Task{
					Name:     "T2",
					WCET:     4,
					BCET:     3,
					Period:   60,
					Deadline: 60,
					Priority: 7,
				},
				WCRT: 0,
			},
			{
				Task: model.Task{
					Name:     "T3",
					WCET:     1,
					BCET:     1,
					Period:   10,
					Deadline: 10,
					Priority: 2,
				},
				WCRT: 0,
			},
		},
	}

	sim.Run(false)

	for _, t := range sim.Tasks {
		fmt.Printf("%+v\n", t)
	}
}
