package plotter

import (
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

type IPlotter interface {
	BarChart(name string)
	Boxplot(name string)
}

type Plotter struct {
	data     []*model.ResponseTimeRes
	location string
}

func NewPlotter(data []*model.ResponseTimeRes, location string) IPlotter {
	plotter := Plotter{
		data:     data,
		location: location,
	}
	return &plotter
}

func (p *Plotter) SavePlot(plot *plot.Plot, name string) {
	if err := plot.Save(900, 300, p.location+name+".svg"); err != nil {
		panic(err)
	}
}

func (p *Plotter) BarChart(name string) {

	m := make(map[string]int)
	for _, task := range p.data {

		tName := task.Name
		val := task.WCRT

		if i, ok := m[tName]; ok {
			if val > i {
				m[tName] = val
			}
		} else {
			m[tName] = val
		}

	}

	var values plotter.Values
	var names []string

	for key, val := range m {
		values = append(values, float64(val))
		names = append(names, key)
	}

	sort.Strings(names)

	pl := plot.New()
	pl.Title.Text = name
	pl.Y.Label.Text = "wcrt"

	barWidth := vg.Points(20)
	bars, err := plotter.NewBarChart(values, barWidth)
	if err != nil {
		panic(err)
	}

	bars.LineStyle.Width = vg.Length(0)
	pl.Add(bars)
	pl.NominalX(names...)

	p.SavePlot(pl, name)
}

func (p *Plotter) Boxplot(name string) {
	taskdata := make(map[string]plotter.Values)
	for _, task := range p.data {
		taskdata[task.Name] = append(taskdata[task.Name], float64(task.WCRT))
	}

	var taskNames []string
	for taskName := range taskdata {
		taskNames = append(taskNames, taskName)
	}
	sort.Strings(taskNames)

	pl := plot.New()
	pl.Title.Text = name
	pl.Y.Label.Text = "wcrt"
	pl.NominalX(taskNames...)
	pl.Y.Min = 0

	for i, taskName := range taskNames {
		values := taskdata[taskName]
		box, err := plotter.NewBoxPlot(vg.Points(20), float64(i), values)
		if err != nil {
			panic(err)
		}
		pl.Add(box)
	}

	p.SavePlot(pl, name)
}
