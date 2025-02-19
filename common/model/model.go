package model

type Task struct {
	Name     string
	WCET     int
	BCET     int
	Period   int
	Deadline int
	Priority int
}
