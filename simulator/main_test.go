package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

func TestAdvanceTime(t *testing.T) {
	sim := Simulator{
		CurrentTime: 0,
	}
	assert.Equal(t, 0, sim.CurrentTime, "CurrentTime should be 0")
	sim.AdvanceTime()
	assert.Equal(t, 1, sim.CurrentTime, "CurrentTime should be 1, after calling AdvanceTime()")
}

func TestRun(t *testing.T) {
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

	sim.Run(true)

	expected := []*Task{
		{
			Task: model.Task{
				Name:     "T1",
				WCET:     1,
				BCET:     0,
				Period:   6,
				Deadline: 6,
				Priority: 1,
			},
			WCRT: 1,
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
			WCRT: 6,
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
			WCRT: 2,
		},
	}

	assert.Equal(t, expected, sim.Tasks, "WCRT differs")
}
