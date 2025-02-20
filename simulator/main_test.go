package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdvanceTime(t *testing.T) {
	sim := Simulator{
		CurrentTime: 0,
	}
	assert.Equal(t, 0, sim.CurrentTime, "CurrentTime should be 0")
	sim.AdvanceTime()
	assert.Equal(t, 1, sim.CurrentTime, "CurrentTime should be 1, after calling AdvanceTime()")
}
