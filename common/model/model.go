package model

type Task struct {
	Name           string `csv:"Task"`
	WCET           int    `csv:"WCET"`
	BCET           int    `csv:"BCET"`
	Period         int    `csv:"Period"`
	Deadline       int    `csv:"Deadline"`
	Priority       int    `csv:"Priority"`
	WCRTInCurRun   int    // The task's WCRT in the current run
	WCRTForAllRuns int    // The task's WCRT across all runs
}

type ResponseTimeRes struct {
	Name string `csv:"Task"`
	WCRT int    `csv:"WCRT"`
}
