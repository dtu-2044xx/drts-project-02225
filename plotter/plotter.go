package plotter

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
)

type IPlotter interface {
	BarChart(name string)
	Boxplot(name string)
}

type Plotter struct {
	data     []*model.ResponseTimeRes
	location string
	width    int
	height   int
}

func NewPlotter(data []*model.ResponseTimeRes, location string) IPlotter {
	plotter := Plotter{
		data:     data,
		location: location,
		width:    800,
		height:   300,
	}
	return &plotter
}

func (p *Plotter) SavePlot(plot *plot.Plot, name string) {
	if err := plot.Save(vg.Length(p.width), vg.Length(p.height), p.location+name+".svg"); err != nil {
		panic(err)
	}
}

func (p *Plotter) getBarWidth(numberOfTasks int) vg.Length {
	space := float64(p.width) / float64(numberOfTasks)
	return vg.Length(space * 0.7)
}

func defaultPlotStyle(pl *plot.Plot, name string, yLabel string, taskNames []string) {
	pl.Title.Text = name
	pl.Y.Label.Text = yLabel
	pl.NominalX(taskNames...)
	pl.Y.Min = 0
	pl.X.Tick.Label.Rotation = math.Pi / 4
	pl.X.Tick.Label.YAlign = draw.YCenter
	pl.X.Tick.Label.XAlign = draw.XRight
}

func extractNumberFromString(s string) (int, error) {

	re := regexp.MustCompile(`\d+`)

	match := re.FindString(s)
	if match == "" {
		return 0, fmt.Errorf("no number found in string: %s", s)
	}

	num, err := strconv.Atoi(match)
	if err != nil {
		return 0, err
	}

	return num, nil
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

	var ids []int

	m2 := make(map[int]model.ResponseTimeRes)

	for key, val := range m {
		num, _ := extractNumberFromString(key)
		rs := model.ResponseTimeRes{Name: key, WCRT: val}
		m2[num] = rs
		ids = append(ids, num)
	}

	sort.Ints(ids)
	values := make(plotter.Values, len(m2))
	names := make([]string, len(m2))

	for i, val := range ids {
		values[i] = float64(m2[val].WCRT)
		names[i] = m2[val].Name
	}

	pl := plot.New()
	defaultPlotStyle(pl, name, "WCRT", names)

	bars, err := plotter.NewBarChart(values, p.getBarWidth(len(values)))
	if err != nil {
		panic(err)
	}

	bars.LineStyle.Width = vg.Length(0)
	pl.Add(bars)

	p.SavePlot(pl, name)
}

func (p *Plotter) Boxplot(name string) {
	taskdata := make(map[string]plotter.Values)
	for _, task := range p.data {
		taskdata[task.Name] = append(taskdata[task.Name], float64(task.WCRT))
	}

	tmp := make(map[int]string, len(taskdata))
	var ids []int
	for taskName := range taskdata {

		num, _ := extractNumberFromString(taskName)
		ids = append(ids, num)
		tmp[num] = taskName
	}

	sort.Ints(ids)
	taskNames := make([]string, len(taskdata))
	for i, val := range ids {
		taskNames[i] = tmp[val]
	}

	pl := plot.New()
	defaultPlotStyle(pl, name, "WCRT", taskNames)

	barWidth := p.getBarWidth(len(taskNames))
	for i, taskName := range taskNames {
		values := taskdata[taskName]
		box, err := plotter.NewBoxPlot(barWidth, float64(i), values)
		if err != nil {
			panic(err)
		}
		pl.Add(box)
	}

	p.SavePlot(pl, name)
}
