package simulator

type TaskReport struct {
	Name        string  `json:"name"`
	ComponentID string  `json:"componentID"`
	CoreID      string  `json:"coreID"`
	AvgResponse float64 `json:"avgResponse"`
	MaxResponse float64 `json:"maxResponse"`
	Schedulable bool    `json:"schedulable"`
	Period      float64 `json:"period"`
}

type ComponentReport struct {
	ID     string `json:"id"`
	CoreID string `json:"coreID"`
}

type CoreReport struct {
	ID          string  `json:"id"`
	Utilization float64 `json:"utilization"`
}

type Report struct {
	Schedulable bool              `json:"schedulable"`
	Tasks       []TaskReport      `json:"tasks"`
	Components  []ComponentReport `json:"components"`
	Cores       []CoreReport      `json:"cores"`
}
