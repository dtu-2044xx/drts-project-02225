package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTest(t *testing.T) {
	expected := 3
	actual := 1 + 2
	assert.Equal(t, expected, actual, "1+2 is somehow not 3?")
}
