#!/bin/bash

testCases=(
    "1-tiny-test-case"
	"2-small-test-case"
	"3-medium-test-case"
	"4-large-test-case"
	"5-huge-test-case"
	"6-gigantic-test-case"
	"7-unschedulable-test-case"
	"8-unschedulable-test-case"
	"9-unschedulable-test-case"
	"10-unschedulable-test-case"
	"11-differing-results-test-case"
	"12-edf-same-periods-test-case"
	"13-rm-supply-demand-test-case"
)

for testCase in "${testCases[@]}"; do
    go run ./epoch/ ./task-specifications/$testCase
    mv ./results/ ./output/$testCase/
done