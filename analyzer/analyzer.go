package analyzer

import (
	"fmt"
	"math"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/epoch/utils"
)

type Analyzer struct {
	cores            []*Core
	saveDemandSupply bool
}

func NewAnalyzer(tasks []*model.Task, archs []*model.Architecture, budgets []*model.Budget, saveDemandSupply bool) *Analyzer {
	cores, _, _ := convertToAnalyzer(archs, budgets, tasks)
	analyzer := Analyzer{
		cores:            cores,
		saveDemandSupply: saveDemandSupply,
	}
	return &analyzer
}

func sbfBDR(alpha float64, delta float64, time float64) float64 {
	if time >= delta {
		return alpha * (time - delta)
	} else {
		return 0
	}
}

func dbfRM(tasks []*Task, currentTask *Task, t float64) float64 {
	sum := 0.0
	for _, taskHP := range tasks {
		if taskHP.priority < currentTask.priority {
			sum += math.Ceil(t/taskHP.period) * taskHP.wcet
		}
	}
	return currentTask.wcet + sum
}

func dbfEDF(tasks []*Task, t float64) float64 {
	sum := 0.0
	for _, task := range tasks {
		if 0 <= task.period && task.period <= t {
			sum += math.Floor(t/task.period) * task.wcet
		}
	}
	return sum
}

func getCriticalPoints(isRM bool, task *Task, tasks []*Task, startDelta float64) []float64 {
	criticalPoints := []float64{}
	criticalPointsTmp := []float64{}

	if isRM {
		// Find the critical points, which are when t = a period from a higher priority task, but still less than the current task's period
		for _, taskHP := range tasks {
			if taskHP.priority < task.priority {
				k := 1.0
				for {
					potentialPoint := taskHP.period * k
					if potentialPoint <= task.period {
						criticalPointsTmp = append(criticalPointsTmp, potentialPoint)
					} else {
						break
					}
					k++
				}
			}
		}
		criticalPointsTmp = append(criticalPointsTmp, startDelta, task.period)
	} else {
		// Calculate the hyperperiod
		var listOfPeriod []int
		for _, task := range tasks {
			listOfPeriod = append(listOfPeriod, int(task.period))
		}
		hyperperiod := utils.LcmOfList(listOfPeriod)
		// Find the critical points, which are when t = a period from any task, but still less than the hyperperiod
		for _, task := range tasks {
			k := 1.0
			for {
				potentialPoint := task.period * k
				if potentialPoint <= float64(hyperperiod) {
					criticalPointsTmp = append(criticalPointsTmp, potentialPoint)
				} else {
					break
				}
				k++
			}
		}
		criticalPointsTmp = append(criticalPointsTmp, startDelta, float64(hyperperiod))
	}

	// Sort in ascending order
	sort.Float64s(criticalPointsTmp)
	// Remove duplicate numbers
	for i, v := range criticalPointsTmp {
		if i == 0 || v != criticalPointsTmp[i-1] {
			criticalPoints = append(criticalPoints, v)
		}
	}
	return criticalPoints
}

func (analyzer *Analyzer) utilizationTest() bool {
	allSchedulable := true
	for _, core := range analyzer.cores {
		n := 0.0
		sum := 0.0

		for _, component := range core.components {
			n += 1.0
			sum += component.alpha
		}

		coreSchedulable := false
		switch core.scheduler {
		case EDF:
			coreSchedulable = sum <= 1.0
		case RM:
			coreSchedulable = sum <= n*(math.Pow(2.0, 1.0/n)-1)
		}
		core.schedulable = coreSchedulable
		allSchedulable = allSchedulable && coreSchedulable
	}
	return allSchedulable
}

func (analyzer *Analyzer) supplyDemandTest() bool {
	allSchedulable := true
	for _, core := range analyzer.cores {
		for _, component := range core.components {
			startDelta := math.Floor(component.delta)
			if component.scheduler == RM {
				componentScheduable := true
				for _, task := range component.tasks {
					taskSchedulable := false
					criticalPoints := getCriticalPoints(true, task, component.tasks, startDelta)

					// Check dbf <= sbf only at the critical points
					for _, t := range criticalPoints {
						dbf := dbfRM(component.tasks, task, t)
						sbf := sbfBDR(component.alpha, component.delta, t)

						component.demand = append(component.demand, model.SDPoint{Time: t, Value: dbf})
						component.supply = append(component.supply, model.SDPoint{Time: t, Value: sbf})

						taskSchedulable = dbf <= sbf
						if taskSchedulable {
							break
						}
					}
					componentScheduable = componentScheduable && taskSchedulable
					task.schedulable = taskSchedulable
				}
				component.schedulable = componentScheduable
				allSchedulable = allSchedulable && componentScheduable
			} else if component.scheduler == EDF {
				criticalPoints := getCriticalPoints(false, nil, component.tasks, startDelta)

				componentSchedulable := true
				for _, t := range criticalPoints {
					dbf := dbfEDF(component.tasks, t)
					sbf := sbfBDR(component.alpha, component.delta, t)

					componentSchedulable = componentSchedulable && dbf <= sbf
					component.demand = append(component.demand, model.SDPoint{Time: t, Value: dbf})
					component.supply = append(component.supply, model.SDPoint{Time: t, Value: sbf})
					if !componentSchedulable {
						break
					}
				}
				component.schedulable = componentSchedulable
				allSchedulable = allSchedulable && componentSchedulable
				if !componentSchedulable {
					for _, task := range component.tasks {
						task.schedulable = false
					}
				}
			}
		}
	}
	return allSchedulable
}

// Runs the real-time analysis, and returns whether or not the tasks are schedulable
func (analyzer *Analyzer) Run() Report {
	report := Report{}

	report.Schedulable = analyzer.utilizationTest() && analyzer.supplyDemandTest()

	for _, core := range analyzer.cores {
		report.Cores = append(report.Cores, CoreReport{
			ID:          core.id,
			Schedulable: core.schedulable,
		})

		for _, component := range core.components {
			report.Components = append(report.Components, ComponentReport{
				ID:          component.id,
				CoreID:      core.id,
				Schedulable: component.schedulable,
				Alpha:       component.alpha,
				Delta:       component.delta,
			})

			for _, task := range component.tasks {
				report.Tasks = append(report.Tasks, TaskReport{
					Name:                 task.id,
					ComponentID:          component.id,
					CoreID:               core.id,
					Schedulable:          task.schedulable,
					ComponentSchedulable: component.schedulable,
				})
			}
		}
	}

	if analyzer.saveDemandSupply {
		// Save the demand and supply for each component
		for _, core := range analyzer.cores {
			for _, component := range core.components {
				// Create demand file
				path := fmt.Sprintf("./results/analyzer-data/supply-demand/%s/demand.json", component.id)
				err := utils.WriteToJSONFile(path, component.demand)
				if err != nil {
					panic(err)
				}
				// Create supply file
				path = fmt.Sprintf("./results/analyzer-data/supply-demand/%s/supply.json", component.id)
				err = utils.WriteToJSONFile(path, component.supply)
				if err != nil {
					panic(err)
				}
			}
		}
	}

	return report
}
