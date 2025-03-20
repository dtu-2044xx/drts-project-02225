package main

import (
	"flag"
	"path/filepath"
	"sort"
	"strings"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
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

	plotTypePtr := flag.String("plotType", "bar", "type of plot")
	pathToInputFilePtr := flag.String("path", "result.csv", "Path to csv file to generate graph from")
	// outputLocationPtr := flag.String("output", "graphs/", "Location of generated graph")
	// outputNamePtr := flag.String("name", "", "Name of output graph")
	flag.Parse()

	path, fileName := filepath.Split(*pathToInputFilePtr)

	csvName := fileNameWithoutExtension(fileName)

	tasks, err := utils.ReadResponseTimeRes(path + csvName)
	if err != nil {
		panic(err)
	}

	var plot *plot.Plot
	if *plotTypePtr == "bar" {
		plot = barChart(tasks)
	} else if *plotTypePtr == "box" {
		plot = boxplot(tasks)
	}

	if err := plot.Save(450, 150, "graphs/"+csvName+".svg"); err != nil {
		panic(err)
	}

}

func barChart(tasks []*model.ResponseTimeRes) *plot.Plot {

	values := make(plotter.Values, len(tasks))
	names := make([]string, len(tasks))
	for i, task := range tasks {
		values[i] = float64(task.WCRT)
		names[i] = task.Name
	}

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

func boxplot(tasks []*model.ResponseTimeRes) *plot.Plot {

	taskdata := make(map[string]plotter.Values)
	for _, task := range tasks {
		taskdata[task.Name] = append(taskdata[task.Name], float64(task.WCRT))
	}

	var taskNames []string
	for taskName := range taskdata {
		taskNames = append(taskNames, taskName)
	}
	sort.Strings(taskNames)

	p := plot.New()
	p.Title.Text = "Boxplots"
	p.Y.Label.Text = "wcrt"
	p.NominalX(taskNames...)

	for i, taskName := range taskNames {
		values := taskdata[taskName]
		box, err := plotter.NewBoxPlot(vg.Points(20), float64(i), values)
		if err != nil {
			panic(err)
		}
		p.Add(box)
	}

	return p
}
