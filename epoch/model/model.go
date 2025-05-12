package model

type Task struct {
	Name        string  `csv:"task_name"`
	WCET        float64 `csv:"wcet"`
	Period      float64 `csv:"period"`
	ComponentID string  `csv:"component_id"`
	Priority    int     `csv:"priority"`
}

type Architecture struct {
	CoreID      string  `csv:"core_id"`
	SpeedFactor float64 `csv:"speed_factor"`
	Scheduler   string  `csv:"scheduler"`
}

type Budget struct {
	ComponentID string  `csv:"component_id"`
	Scheduler   string  `csv:"scheduler"`
	Budget      float64 `csv:"budget"`
	Period      float64 `csv:"period"`
	CoreID      string  `csv:"core_id"`
	Priority    int     `csv:"priority"`
}

type SDPoint struct {
	Time  float64 `json:"time"`
	Value float64 `json:"value"`
}

type Solution struct {
	TaskName             string  `csv:"task_name"`
	ComponentID          string  `csv:"component_id"`
	TaskSchedulable      bool    `csv:"task_schedulable"`
	AvgResponseTime      float64 `csv:"avg_response_time"`
	MaxResponseTime      float64 `csv:"max_response_time"`
	ComponentSchedulable bool    `csv:"component_schedulable"`
}
