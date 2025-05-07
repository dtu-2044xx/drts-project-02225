package main

import (
	"fmt"
	"math"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

type RTA struct {
	cores []*Core
}

func NewRTA(tasks []*model.Task, archs []*model.Architecture, budgets []*model.Budget) *RTA {
	cores, _, _ := convertToRTA(archs, budgets, tasks)
	rta := RTA{
		cores: cores,
	}
	return &rta
}

func sbf(alpha float64, delta float64, time float64) float64 {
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

func coresAreSchedulable(cores []*Core) bool {
	for _, core := range cores {
		n := 0.0
		sum := 0.0

		for _, component := range core.components {
			n += 1.0
			sum += component.alpha
		}

		schedulable := false
		switch core.scheduler {
		case EDF:
			schedulable = sum <= 1.0
		case RM:
			schedulable = sum <= n*(math.Pow(2.0, 1.0/n)-1)
		}
		if !schedulable {
			fmt.Printf("%s NOT schedulable\n", core.id)
			return false
		}
	}

	return true
}

func componentsAreSchedulable(cores []*Core) bool {
	for _, core := range cores {
		for _, component := range core.components {
			startDelta := math.Floor(component.delta)

			if component.scheduler == RM {
				for _, task := range component.tasks {
					taskSchedulable := false

					criticalPoints := []float64{}
					criticalPointsTmp := []float64{}
					// Find the critical points, which are when t = a period from a higher priority task, but still less than the current task's period
					for _, taskHP := range component.tasks {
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
					criticalPointsTmp = append(criticalPointsTmp, startDelta)
					criticalPointsTmp = append(criticalPointsTmp, task.period)
					// Sort in ascending order
					sort.Float64s(criticalPointsTmp)
					// Remove duplicate numbers
					for i, v := range criticalPointsTmp {
						if i == 0 || v != criticalPointsTmp[i-1] {
							criticalPoints = append(criticalPoints, v)
						}
					}

					// Check dbf <= sbf only at the critical points
					for _, t := range criticalPoints {
						dbf := dbfRM(component.tasks, task, t)
						sbf := sbf(component.alpha, component.delta, t)

						component.demand = append(component.demand, model.SDPoint{Time: t, Value: dbf})
						component.supply = append(component.supply, model.SDPoint{Time: t, Value: sbf})

						taskSchedulable = dbf <= sbf
						if taskSchedulable {
							break
						}
					}

					if !taskSchedulable {
						fmt.Printf("%s NOT schedulable\n", task.id)
						return false
					}

				}
			} else if component.scheduler == EDF {
				var listOfPeriod []int

				for _, task := range component.tasks {
					listOfPeriod = append(listOfPeriod, int(task.period))
				}

				hyperperiod := utils.LcmOfList(listOfPeriod)

				for t := startDelta; t < float64(hyperperiod); t += 0.1 {
					dbf := dbfEDF(component.tasks, t)
					sbf := sbf(component.alpha, component.delta, t)
					componentSchedulable := dbf <= sbf
					if !componentSchedulable {
						fmt.Printf("%s NOT schedulable\n", component.id)
						component.demand = append(component.demand, model.SDPoint{Time: t, Value: dbf})
						component.supply = append(component.supply, model.SDPoint{Time: t, Value: sbf})
						return false
					}
					component.demand = append(component.demand, model.SDPoint{Time: t, Value: dbf})
					component.supply = append(component.supply, model.SDPoint{Time: t, Value: sbf})
				}
			}
		}
	}
	return true
}

// Runs the real-time analysis, and returns whether or not the tasks are schedulable
func (rta *RTA) Run() bool {

	if coresAreSchedulable(rta.cores) && componentsAreSchedulable(rta.cores) {
		fmt.Print("All schedulable\n")
		return true
	} else {
		fmt.Print("NOT schedulable\n")
		return false
	}

}
