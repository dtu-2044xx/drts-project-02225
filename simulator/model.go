package main

import "gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"

type Task struct {
	model.Task
	WCRT int
}

type Job struct {
	AssociatedTask *Task
	Release        int
	Time           int
	Response       int
}
