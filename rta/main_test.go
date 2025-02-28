package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRTA(t *testing.T) {
	assert.True(t, rta(), "RTA did not return true")
}
