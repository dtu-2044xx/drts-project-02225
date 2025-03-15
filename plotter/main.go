package main

import (
	"os"
	"path/filepath"
	"strings"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func fileNameWithoutExtension(fileName string) string {
	if pos := strings.LastIndexByte(fileName, '.'); pos != -1 {
		return fileName[:pos]
	}
	return fileName
}

func main() {

	if len(os.Args) < 2 {
		panic("Please provide path to csv file")
	}

	path, fileName := filepath.Split(os.Args[1])

	csvName := fileNameWithoutExtension(fileName)

	tasks, _ := utils.ReadResponseTimeRes(path + csvName)

	values := make(plotter.Values, len(tasks))
	names := make([]string, len(tasks))
	for i, task := range tasks {
		values[i] = float64(task.WCRT)
		names[i] = task.Name
	}

	plot := barChart(values, names)

	err := plot.Save(450, 150, "graphs/"+csvName+".svg")
	if err != nil {
		panic(err)
	}

}

func barChart(values plotter.Values, names []string) *plot.Plot {
	p := plot.New()
	p.Title.Text = "Bar Plot"
	p.Y.Label.Text = "wcrt"

	barWidth := vg.Points(20)
	bars, err := plotter.NewBarChart(values, barWidth)
	if err != nil {
		panic(err)
	}

	bars.LineStyle.Width = vg.Length(0)
	p.Add(bars)
	p.NominalX(names...)

	return p
}
