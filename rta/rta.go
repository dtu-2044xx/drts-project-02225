package main

import (
	"math"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/utils"
)

type resource struct {
	alpha float64
	delta float64
}

type IRTA interface {
	Run() bool
}

type RTA struct {
	Tasks   []*model.Task
	Archs   []*model.Architecture
	Budgets []*model.Budget
}

func NewRTA(tasks []*model.Task, archs []*model.Architecture, budgets []*model.Budget) IRTA {
	rta := RTA{
		Tasks:   tasks,
		Archs:   archs,
		Budgets: budgets,
	}
	return &rta
}

// Sorts the RTA's tasks by decreasing priority. I.e. the highest priority task is the first element.
func (rta *RTA) SortTasks() {
	sort.Slice(rta.Tasks, func(i, j int) bool {
		return rta.Tasks[i].Priority < rta.Tasks[j].Priority
	})
}

func (rta *RTA) sbf(resource resource, time float64) float64 {
	if time >= resource.delta {
		return resource.alpha * (time - resource.delta)
	} else {
		return 0
	}
}

func alpha(BudgetInt int, PeriodInt int) float64 {
	return float64(BudgetInt) / float64(PeriodInt)
}

func delta(PeriodInt int, BudgetInt int) float64 {
	return (2 * (float64(PeriodInt) - float64(BudgetInt)))
}

// Runs the real-time analysis, and returns whether or not the tasks are schedulable
func (rta *RTA) Run() bool {
	rta.SortTasks()

	// Checks core schedulability
	for _, core := range rta.Archs {
		n := 0.0
		sum := 0.0
		schedulable := false

		for _, component := range rta.Budgets {
			if component.CoreID == core.CoreID {
				n += 1.0
				sum += alpha(component.BudgetInt, component.PeriodInt)
			}
		}

		if core.Scheduler == "EDF" {
			schedulable = sum <= 1.0
		} else if core.Scheduler == "RM" {
			schedulable = sum <= n*(math.Pow(2.0, 1.0/n)-1)
		}

		if !schedulable {
			return false
		}
	}

	// Check component schedulability
	for _, core := range rta.Archs {
		for _, component := range rta.Budgets {
			if component.CoreID == core.CoreID {
				currComponentRessource := resource{alpha(component.BudgetInt, component.PeriodInt), delta(component.PeriodInt, component.BudgetInt)}
				startDelta := int(math.Floor(delta(component.PeriodInt, component.BudgetInt)))
				if component.Scheduler == "RM" {
					for _, task := range rta.Tasks {
						if task.ComponentID == component.ComponentID {
							taskSchedulable := false

							for t := startDelta; t < task.PeriodInt; t++ {
								sum := 0
								for _, taskHP := range rta.Tasks {
									if taskHP.ComponentID == component.ComponentID && taskHP.Priority < task.Priority {
										sum += int(math.Ceil(float64(t)/float64(taskHP.PeriodInt))) * taskHP.WCETInt
									}
								}

								dbf := task.WCETInt + sum

								sbf := rta.sbf(currComponentRessource, float64(t))
								taskSchedulable = float64(dbf) <= sbf
								if taskSchedulable {
									break
								}
							}
							if !taskSchedulable {
								return false
							}
						}
					}
				} else if component.Scheduler == "EDF" {
					var listOfPeriod []int

					for _, task := range rta.Tasks {
						if task.ComponentID == component.ComponentID {
							listOfPeriod = append(listOfPeriod, int(task.Period))
						}
					}

					hyperperiod := utils.LcmOfList(listOfPeriod)
					for t := startDelta; t < hyperperiod; t++ {
						sum := 0
						for _, task := range rta.Tasks {
							if task.ComponentID == component.ComponentID {
								sum += int(math.Floor(float64(t)/float64(task.PeriodInt))) * task.WCETInt
								componentSchedulable := float64(sum) <= rta.sbf(currComponentRessource, float64(t))
								if !componentSchedulable {
									return false
								}
							}
						}
					}
				}
			}
		}
	}

	return true
}
