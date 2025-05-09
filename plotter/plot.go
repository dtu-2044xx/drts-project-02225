package plotter

import (
	"os/exec"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

type TaskData struct {
	Arrivals   []float64    `json:"arrivals"`
	Executions [][2]float64 `json:"executions"`
	Color      string       `json:"color"`
}

func PlotTimeDiagram(data map[string]TaskData) {
	utils.WriteToJSONFile("./results/timediagram/timedata.json", data)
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
