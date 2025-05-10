package simulator

import (
	"container/heap"
	"fmt"
	"math"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

func (su *SimUnit) checkIfComponentWasPaused(coreCurrentTime float64) {
	// Check if the component was paused
	timePaused := coreCurrentTime - su.currentTime
	if timePaused > 0.0 {
		su.logging.Logf(su.currentTime, "Time paused is %f", timePaused)
		eventsTmp := []*Event{}
		for su.eq.Len() > 0 {
			eventsTmp = append(eventsTmp, heap.Pop(su.eq).(*Event))
		}
		for _, ev := range eventsTmp {
			if ev.eventType == COMPLETED {
				ev.time += timePaused
			} else if ev.eventType == ARRIVAL && ev.time < coreCurrentTime {
				ev.time = coreCurrentTime
			}
			heap.Push(su.eq, ev)
		}
		su.currentTime = coreCurrentTime
	}
}

func (su *SimUnit) printEventQueue(msg string) {
	su.logging.Logf(su.currentTime, "%s", msg)
	for _, event := range *su.eq {
		su.logging.Logf(su.currentTime, "\t%s event for %s with time %.50f", event.eventType, event.job.getName(), event.time)
	}
}

func (su *SimUnit) updateCoreUtilization(finalCalc bool, deadline float64) {
	timeSinceLastEvent := su.currentTime - su.core.prevEvTime
	coreWasBusy := su.currentJob != nil
	if coreWasBusy {
		su.core.totalTimeExecuting += timeSinceLastEvent
	}
	if finalCalc {
		su.core.utilization = su.core.totalTimeExecuting / deadline
	}
}

func (su *SimUnit) nextEventExceedsDeadline(isComponent bool, deadline float64) bool {
	if round((*su.eq)[0].time) > round(deadline) {
		su.logging.Logf(su.currentTime, "Time to advance to is %f. Deadline is %f: %t. Pausing simulation.", (*su.eq)[0].time, deadline)
		su.logging.Log(su.currentTime, "Event queue before pause:\n")
		for _, event := range *su.eq {
			su.logging.Logf(su.currentTime, "\t%s event for %s with time %f", event.eventType, event.job.getName(), event.time)
		}
		if su.currentJob != nil {
			su.currentJob.executionTime -= deadline - su.currentTime
			su.currentJob.task.addExecution(su.currentTime, deadline, isComponent)
		}
		if !isComponent {
			su.core.prevEvTime = su.currentTime
		}
		su.currentTime = deadline
		if !isComponent {
			su.updateCoreUtilization(true, deadline)
		}
		return true
	}
	return false
}

func (su *SimUnit) updateCompletedEventsTimes(isEDF, isRM bool, completedEv *Event) {
	// Increase the execution time for all COMPLETED events with a lower importance and increase execution time for new event for all COMPLETED events with higher importance
	eventsTmp := []*Event{}
	for su.eq.Len() > 0 {
		eventsTmp = append(eventsTmp, heap.Pop(su.eq).(*Event))
	}
	for _, event := range eventsTmp {
		isEDFAndLessImportant := isEDF && event.job.deadline > su.currentEv.job.deadline
		isRMAndLessImportant := isRM && event.job.getPriority() > su.currentEv.job.getPriority()

		if event.eventType == ARRIVAL {
		} else if isEDFAndLessImportant || isRMAndLessImportant {
			event.time += su.currentEv.job.executionTime
		} else {
			completedEv.time += event.job.executionTime
		}
		heap.Push(su.eq, event)
	}
	heap.Push(su.eq, completedEv)
	su.logging.Logf(su.currentTime, "Pushed completed event for %s into the event queue with time %f. It now has length %d.", completedEv.job.getName(), completedEv.time, su.eq.Len())

}

func (su *SimUnit) updateDemandList() {
	su.component.demandList = append(su.component.demandList, demand{
		absoluteDeadline: su.currentEv.job.deadline,
		wcet:             su.currentEv.job.task.wcet * su.component.core.speedFactor,
	})
}

func (su *SimUnit) startNewJob(isRM, isEDF bool) {
	if su.currentJob == nil {
		su.logging.Log(su.currentTime, "No job is currently selected. Switching to new job.")
		su.currentJob = su.currentEv.job
	} else {
		// Check for preemption
		RMPreempt := isRM && su.currentEv.job.getPriority() < su.currentJob.getPriority()
		EDFPreempt := isEDF && su.currentEv.job.deadline < su.currentJob.deadline
		if RMPreempt || EDFPreempt {
			su.logging.Logf(su.currentTime, "Preemption is performed. Switching to new job %s.\n", su.currentJob.getName())
			su.currentJob = su.currentEv.job
		} else {
			su.logging.Log(su.currentTime, "Preemption is NOT performed. Keeping current job.")
		}
	}
}

func (su *SimUnit) createNextArrivalEvent(isComponent bool) {
	var nextArrivalEvent *Event
	if isComponent {

		// Update response time for task
		responseTime := su.currentTime - su.currentJob.arrivalTime
		su.logging.Logf(su.currentTime, "Job for task %s just finished. Arrival time was %f. Response time is %f", su.currentJob.task.taskName, su.currentJob.arrivalTime, responseTime)
		su.currentJob.task.UpdateResponseTime(responseTime)

		// Create next job for task
		nextArrivalEvent = &Event{
			job: &Job{
				executionTime: su.currentJob.task.wcet,
				arrivalTime:   su.currentJob.task.nextArrivalTime,
				deadline:      su.currentJob.task.nextArrivalTime + su.currentJob.task.period,
				task:          su.currentJob.task,
			},
			time:      math.Max(su.currentTime, su.currentJob.task.nextArrivalTime),
			eventType: ARRIVAL,
		}
		nextArrivalEvent.job.setExecutionTime(su.distribution)

		// Update the task's nextArrivalTime
		su.currentJob.task.nextArrivalTime += su.currentJob.task.period
		su.currentJob.task.arrivals = append(su.currentJob.task.arrivals, su.currentJob.arrivalTime)
	} else {
		su.logging.Logf(su.currentTime, "Job for component %s just finished.", su.currentJob.component.id)
		// Create next job for component
		nextArrivalEvent = &Event{
			job: &Job{
				executionTime:    su.currentJob.component.budget,
				arrivalTime:      su.currentJob.component.nextArrivalTime,
				deadline:         su.currentJob.component.nextArrivalTime + su.currentJob.component.period,
				component:        su.currentJob.component,
				componentSimUnit: su.currentJob.componentSimUnit,
			},
			time:      math.Max(su.currentTime, su.currentJob.component.nextArrivalTime),
			eventType: ARRIVAL,
		}
		// Update the component's nextArrivalTime
		su.currentJob.component.nextArrivalTime += su.currentJob.component.period
	}
	heap.Push(su.eq, nextArrivalEvent)
	su.logging.Logf(su.currentTime, "Pushed new job for %s that arrives at %f.", su.currentJob.getName(), nextArrivalEvent.time)

}

func (su *SimUnit) decideNextJob() {
	// Check if there is a completion event in the queue, if so then that event's job becomes the current job
	su.currentJob = nil
	eventsTmp := []*Event{}
	for su.eq.Len() > 0 {
		eventsTmp = append(eventsTmp, heap.Pop(su.eq).(*Event))
	}
	for _, event := range eventsTmp {
		if su.currentJob == nil && event.eventType == COMPLETED {
			su.currentJob = event.job
		}
		heap.Push(su.eq, event)
	}
}

func (su *SimUnit) updateDemandSum(timeToSkipTo float64) {
	newDemandList := []demand{}
	sort.Slice(su.component.demandList, func(i, j int) bool {
		return su.component.demandList[i].absoluteDeadline < su.component.demandList[j].absoluteDeadline
	})
	for _, demand := range su.component.demandList {
		if demand.absoluteDeadline <= timeToSkipTo {
			su.component.totalDemand += demand.wcet
			su.component.demand = append(su.component.demand, model.SDPoint{Time: demand.absoluteDeadline, Value: su.component.totalDemand})
		} else {
			newDemandList = append(newDemandList, demand)
		}
	}
	su.component.demandList = newDemandList
	su.component.demand = append(su.component.demand, model.SDPoint{Time: timeToSkipTo, Value: su.component.totalDemand})
}

func (su *SimUnit) updateCoreSupply(timeToSkipTo float64) {
	// Record the supply when a component starts runing
	su.currentJob.component.supply = append(su.currentJob.component.supply, model.SDPoint{Time: su.currentTime, Value: su.currentJob.component.totalCoreSupply})
	// Record the supply when a component is paused/finished
	su.currentJob.component.totalCoreSupply += (timeToSkipTo - su.currentTime) * su.core.speedFactor
	su.currentJob.component.supply = append(su.currentJob.component.supply, model.SDPoint{Time: timeToSkipTo, Value: su.currentJob.component.totalCoreSupply})
}

func (su *SimUnit) Run(isComponent bool, coreCurrentTime, deadline float64) {
	if isComponent {
		su.checkIfComponentWasPaused(coreCurrentTime)
	}

	su.printEventQueue("Event queue after pause\n")

	// Run the simulation until the deadline has been reached
	for {
		if su.nextEventExceedsDeadline(isComponent, deadline) {
			return
		}

		// Get latest event
		su.currentEv = heap.Pop(su.eq).(*Event)
		su.logging.Logf(su.currentTime, "Popped event: %s for %s with time %f. Event queue length is now %d.", su.currentEv.eventType, su.currentEv.job.getName(), su.currentEv.time, su.eq.Len())

		// Stop simulation if we're about to go back in time
		if round(su.currentEv.time) < round(su.currentTime) {
			msg := fmt.Sprintf("Going backwards, to %f\n", su.currentEv.time)
			su.logging.Log(su.currentTime, msg)
			panic(msg)
		}

		if su.currentJob != nil {
			su.currentJob.executionTime -= su.currentEv.time - su.currentTime
			su.currentJob.task.addExecution(su.currentTime, su.currentEv.time, isComponent)
		}

		su.logging.Logf(su.currentTime, "Advancing time to %f.", su.currentEv.time)
		if !isComponent {
			su.core.prevEvTime = su.currentTime
		}
		su.currentTime = su.currentEv.time

		// Update core utilization
		if !isComponent && su.currentTime != 0.0 {
			su.updateCoreUtilization(false, deadline)
		}

		// Handle the event
		switch su.currentEv.eventType {
		case ARRIVAL:
			isRM := su.getScheduler() == RM
			isEDF := su.getScheduler() == EDF

			if isRM && su.currentJob != nil {
				su.logging.Logf(su.currentTime, "New job's priority: %d. Current job's priority: %d", su.currentEv.job.getPriority(), su.currentJob.getPriority())
			} else if isEDF && su.currentJob != nil {
				su.logging.Logf(su.currentTime, "New job's deadline: %f. Current job's deadline: %f", su.currentEv.job.deadline, su.currentJob.deadline)
			}

			// Create COMPLETED event for new job
			completedEv := &Event{
				job:       su.currentEv.job,
				time:      su.currentTime + su.currentEv.job.executionTime,
				eventType: COMPLETED,
			}
			su.currentEv.job.completedEv = completedEv

			su.updateCompletedEventsTimes(isEDF, isRM, completedEv)

			if isComponent {
				su.updateDemandList()
			}

			su.startNewJob(isRM, isEDF)

		case COMPLETED:
			if isComponent {
				su.logging.Logf(su.currentTime, "Current job is %s\n", su.currentJob.task.taskName)
			}

			su.createNextArrivalEvent(isComponent)
			su.decideNextJob()
		}

		timeToSkipTo := (*su.eq)[0].time
		su.logging.Logf(su.currentTime, "Time to skip to is %f. Time skip is %f", timeToSkipTo, timeToSkipTo-su.currentTime)

		if isComponent {
			su.updateDemandSum(timeToSkipTo)
		} else {
			if su.currentJob == nil {
				su.logging.Log(su.currentTime, "There are no current job to run\n")
			} else if timeToSkipTo <= su.currentTime {
				su.logging.Logf(su.currentTime, "Time to skip to is %f, so no component can run\n", timeToSkipTo)
			} else if timeToSkipTo > deadline {
				su.logging.Logf(su.currentTime, "Time to skip to is %f, stopping core simulation\n", timeToSkipTo)
			} else {
				su.logging.Logf(su.currentTime, "Running component %s until %f.", su.currentJob.component.id, timeToSkipTo)
				su.currentJob.componentSimUnit.Run(true, su.currentTime, timeToSkipTo)
				su.updateCoreSupply(timeToSkipTo)
			}
		}
	}
}

func (job *Job) getPriority() int {
	if job.component != nil && job.task != nil {
		panic("Neither component nor task is nil.")
	} else if job.component != nil {
		return job.component.priority
	} else if job.task != nil {
		return job.task.priority
	} else {
		panic("Both component and task are nil.")
	}
}

func (su *SimUnit) getScheduler() Scheduler {
	if su.component != nil && su.core != nil {
		panic("Neither component nor task is nil.")
	} else if su.component != nil {
		return su.component.scheduler
	} else if su.core != nil {
		return su.core.scheduler
	} else {
		panic("Both component and task are nil.")
	}
}

func (job *Job) getName() string {
	if job.component != nil && job.task != nil {
		panic("Neither component nor task is nil.")
	} else if job.component != nil {
		return job.component.id
	} else if job.task != nil {
		return job.task.taskName
	} else {
		panic("Both component and task are nil.")
	}
}
