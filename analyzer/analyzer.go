package analyzer

import (
	"fmt"
	"math"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

type Analyzer struct {
	cores            []*Core
	sbfFunc          SBFFunction
	saveDemandSupply bool
}

func NewAnalyzer(tasks []*model.Task, archs []*model.Architecture, budgets []*model.Budget, sbfFunc SBFFunction, saveDemandSupply bool) *Analyzer {
	cores, _, _ := convertToAnalyzer(archs, budgets, tasks)
	analyzer := Analyzer{
		cores:            cores,
		sbfFunc:          sbfFunc,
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

func sbfPRM(theta, pi, time float64) float64 {
	k := math.Max(math.Floor((time-(pi-theta))/pi), 1.0)
	lower := (k+1)*pi - 2*theta
	upper := (k+1)*pi - theta
	if lower <= time && time < upper {
		return time - (k+1)*(pi-theta)
	} else {
		return (k - 1) * theta
	}
}

func getCriticalPointsRM(task *Task, tasks []*Task, startDelta float64) []float64 {
	criticalPoints := []float64{}
	criticalPointsTmp := []float64{}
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

func getCriticalPointsEDF(tasks []*Task, startDelta float64) []float64 {
	var listOfPeriod []int
	for _, task := range tasks {
		listOfPeriod = append(listOfPeriod, int(task.period))
	}
	hyperperiod := utils.LcmOfList(listOfPeriod)

	criticalPoints := []float64{}
	criticalPointsTmp := []float64{}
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
					criticalPoints := getCriticalPointsRM(task, component.tasks, startDelta)

					// Check dbf <= sbf only at the critical points
					for _, t := range criticalPoints {
						dbf := dbfRM(component.tasks, task, t)
						var sbf float64
						if analyzer.sbfFunc == BDR {
							sbf = sbfBDR(component.alpha, component.delta, t)
						} else if analyzer.sbfFunc == PRM {
							sbf = sbfPRM(component.budget, component.period, t)
						}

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
				criticalPoints := getCriticalPointsEDF(component.tasks, startDelta)

				for _, t := range criticalPoints {
					dbf := dbfEDF(component.tasks, t)
					var sbf float64
					if analyzer.sbfFunc == BDR {
						sbf = sbfBDR(component.alpha, component.delta, t)
					} else if analyzer.sbfFunc == PRM {
						sbf = sbfPRM(component.budget, component.period, t)
					}
					componentSchedulable := dbf <= sbf
					component.schedulable = componentSchedulable
					allSchedulable = allSchedulable && componentSchedulable
					if !componentSchedulable {
						for _, task := range component.tasks {
							task.schedulable = false
						}
					}
					component.demand = append(component.demand, model.SDPoint{Time: t, Value: dbf})
					component.supply = append(component.supply, model.SDPoint{Time: t, Value: sbf})
				}
			}
		}
	}
	return allSchedulable
}

// Runs the real-time analysis, and returns whether or not the tasks are schedulable
func (analyzer *Analyzer) Run() Result {
	result := Result{}

	result.Schedulable = analyzer.utilizationTest() && analyzer.supplyDemandTest()

	for _, core := range analyzer.cores {
		result.Cores = append(result.Cores, CoreResult{
			ID:          core.id,
			Schedulable: core.schedulable,
		})

		for _, component := range core.components {
			result.Components = append(result.Components, ComponentResult{
				ID:          component.id,
				CoreID:      core.id,
				Schedulable: component.schedulable,
				Alpha:       component.alpha,
				Delta:       component.delta,
			})

			for _, task := range component.tasks {
				result.Tasks = append(result.Tasks, TaskResult{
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
				path := fmt.Sprintf("./results/analyzer/%s/demand.json", component.id)
				err := utils.WriteToJSONFile(path, component.demand)
				if err != nil {
					panic(err)
				}
				// Create supply file
				path = fmt.Sprintf("./results/analyzer/%s/supply.json", component.id)
				err = utils.WriteToJSONFile(path, component.supply)
				if err != nil {
					panic(err)
				}
			}
		}
	}

	return result
}
