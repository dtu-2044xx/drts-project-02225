package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

func TestRTA(t *testing.T) {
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
	assert.True(t, rta.Run(), "RTA did not return true")
}
