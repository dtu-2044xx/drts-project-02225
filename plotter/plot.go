package plotter

import (
	"os/exec"
)

type TaskData struct {
	Arrivals   []float64    `json:"arrivals"`
	Executions [][2]float64 `json:"executions"`
	Color      string       `json:"color"`
}

func PlotTimeDiagram() {
	cmd := exec.Command("python3", "/workspaces/drts-project/plotter/plot_timediagram.py")
	err := cmd.Run()
	if err != nil {
		panic(err)
	}
}

func PlotSupplyDemand() {
	cmd := exec.Command("python3", "/workspaces/drts-project/plotter/plot_supply_demand.py")
	err := cmd.Run()
	if err != nil {
		panic(err)
	}
}
