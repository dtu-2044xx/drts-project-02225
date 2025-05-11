package plotter

import (
	"os/exec"
	"path/filepath"
	"sync"
)

func PlotTimeDiagram(wg *sync.WaitGroup) {

	defer wg.Done()

	files, err := filepath.Glob(filepath.Join("./results/timediagram/", "*json"))
	if err != nil {
		panic(err)
	}

	for _, file := range files {
		wg.Add(1)
		go func(filePath *string) {
			defer wg.Done()
			cmd := exec.Command("python3", "./plotter/plot_timediagram.py", *filePath)
			cmd.Run()
		}(&file)
	}

}

func PlotSupplyDemand(wg *sync.WaitGroup) {
	defer wg.Done()

	cmd := exec.Command("python3", "./plotter/plot_supply_demand.py")
	err := cmd.Run()
	if err != nil {
		panic(err)
	}

}

func PlotBoxplot(wg *sync.WaitGroup) {
	defer wg.Done()
	cmd := exec.Command("python3", "./plotter/boxplot.py")
	err := cmd.Run()
	if err != nil {
		panic(err)
	}
}
