package plotter

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
)

func PlotTimeDiagram(wg *sync.WaitGroup, width int) {

	defer wg.Done()

	files, err := filepath.Glob(filepath.Join("./results/timediagram/", "*json"))
	if err != nil {
		panic(err)
	}

	for _, file := range files {
		wg.Add(1)
		go func(filePath *string) {
			defer wg.Done()
			cmd := exec.Command("python3", "./plotter/plot_timediagram.py", *filePath, "--slice-width", strconv.Itoa(width))
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
		}(&file)
	}

}

func PlotSupplyDemand(wg *sync.WaitGroup) {
	defer wg.Done()

	cmd := exec.Command("python3", "./plotter/plot_supply_demand.py")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err != nil {
		panic(err)
	}

}

func PlotBoxplot(wg *sync.WaitGroup) {
	defer wg.Done()

	files, err := filepath.Glob(filepath.Join("./results/boxplot/", "*json"))
	if err != nil {
		panic(err)
	}

	for _, file := range files {
		wg.Add(1)
		go func(filePath *string) {
			defer wg.Done()
			cmd := exec.Command("python3", "./plotter/boxplot.py", *filePath)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			err := cmd.Run()
			if err != nil {
				panic(err)
			}
		}(&file)
	}
}
