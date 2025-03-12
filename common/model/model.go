package model

type Task struct {
	Name     string `csv:"Task"`
	WCET     int    `csv:"WCET"`
	BCET     int    `csv:"BCET"`
	Period   int    `csv:"Period"`
	Deadline int    `csv:"Deadline"`
	Priority int    `csv:"Priority"`
	WCRT     int
}

type ResponseTimeRes struct {
	Name string `csv:"Task"`
	WCRT int    `csv:"WCRT"`
}
