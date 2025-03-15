package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

func TestGivenTestCases(t *testing.T) {
	filenames := []string{"TC1", "TC2", "TC3"}
	expectedResults := []bool{true, false, true}

	for idx, testName := range filenames {
		filepath := fmt.Sprintf("../task-specifications/exercise-%s", testName)
		tasks, _ := utils.ReadTasks(filepath)
		rta := NewRTA(tasks)
		assert.Equal(t, expectedResults[idx], rta.Run(), "RTA did not return true")
	}
}
