package main

import (
	"flag"
	"path/filepath"
	"strings"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/plotter"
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
	outputLocationPtr := flag.String("output", "graphs/", "Location of generated graph")
	outputNamePtr := flag.String("name", "", "Name of output graph")
	flag.Parse()

	path, fileName := filepath.Split(*pathToInputFilePtr)

	csvName := fileNameWithoutExtension(fileName)

	tasks, err := utils.ReadResponseTimeRes(path + csvName)
	if err != nil {
		panic(err)
	}

	var name string

	if *outputNamePtr == "" {
		if *plotTypePtr == "bar" {
			name = "BarChart"
		} else if *plotTypePtr == "box" {
			name = "Boxplot"
		}
	} else {
		name = *outputNamePtr
	}

	p := plotter.NewPlotter(tasks, *outputLocationPtr)
	if *plotTypePtr == "bar" {
		p.BarChart(name)
	} else if *plotTypePtr == "box" {
		p.Boxplot(name)
	}

}
