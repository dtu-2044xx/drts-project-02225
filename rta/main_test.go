package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func TestRTA(t *testing.T) {
	tasks := utils.ReadTasks("../task-specifications/test-1")
	rta := NewRTA(tasks)
	assert.True(t, rta.Run(), "RTA did not return true")
}
