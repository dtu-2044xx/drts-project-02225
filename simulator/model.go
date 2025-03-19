package main

import "gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"

type Job struct {
	AssociatedTask *model.Task
	Release        int
	Time           int
	Response       int
}

type DistributionType int

const (
	Uniform     DistributionType = iota // Uniform distribution
	Poisson                             // Poisson distribution
	Exponential                         // Exponential distribution
	Normal                              // Normal distribution
)
