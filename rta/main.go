package main

import (
	"fmt"
	"math"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

func main() {
	fmt.Printf("%+v\n", rta())
}

func rta() bool {
	Tasks := []model.Task{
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

	sort.Slice(Tasks, func(i, j int) bool {
		return Tasks[i].Priority < Tasks[j].Priority
	})

	for i, t := range Tasks {
		I := 0
		var R_prev int
		for {
			R := I + t.WCET
			R_prev = R
			if R > t.Deadline {
				return false
			}
			for j := range i {
				I += int(math.Ceil(float64(R)/float64(Tasks[j].Period))) * Tasks[j].WCET
			}
			if R == R_prev {
				break
			}
		}
	}
	return true
}
