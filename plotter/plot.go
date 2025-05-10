package plotter

import (
	"os/exec"
)

func PlotTimeDiagram() {
	cmd := exec.Command("python3", "./plotter/plot_timediagram.py")
	err := cmd.Run()
	if err != nil {
		panic(err)
	}
}

func PlotSupplyDemand() {
	cmd := exec.Command("python3", "./plotter/plot_supply_demand.py")
	err := cmd.Run()
	if err != nil {
		panic(err)
	}
}

func PlotBoxplot() {
	cmd := exec.Command("python3", "./plotter/boxplot.py")
	err := cmd.Run()
	if err != nil {
		panic(err)
	}
}
