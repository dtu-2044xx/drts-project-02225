package plotter

import (
	"os/exec"
)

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

func PlotBoxplot() {
	cmd := exec.Command("python3", "/workspaces/drts-project/plotter/boxplot.py")
	err := cmd.Run()
	if err != nil {
		panic(err)
	}
}
