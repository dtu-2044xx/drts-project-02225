package simulator

import (
	"container/heap"
	"fmt"
	"math"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

func (ce *Exe) checkIfComponentWasPaused(coreCurrentTime float64) {
	// Check if the component was paused
	timePaused := coreCurrentTime - ce.currentTime
	if timePaused > 0.0 {
		ce.logging.Logf(ce.currentTime, "Time paused is %f", timePaused)
		eventsTmp := []*Event{}
		for ce.eq.Len() > 0 {
			eventsTmp = append(eventsTmp, heap.Pop(ce.eq).(*Event))
		}
		for _, ev := range eventsTmp {
			if ev.eventType == COMPLETED {
				ev.time += timePaused
			} else if ev.eventType == ARRIVAL && ev.time < coreCurrentTime {
				ev.time = coreCurrentTime
			}
			heap.Push(ce.eq, ev)
		}
		ce.currentTime = coreCurrentTime
	}
}

func (ce *Exe) printEventQueue(msg string) {
	ce.logging.Logf(ce.currentTime, "%s", msg)
	for _, event := range *ce.eq {
		ce.logging.Logf(ce.currentTime, "\t%s event for %s with time %.50f", event.eventType, event.job.getName(), event.time)
	}
}

func (ce *Exe) updateCoreUtilization(finalCalc bool, deadline float64) {
	timeSinceLastEvent := ce.currentTime - ce.prevEvTime
	coreWasBusy := ce.currentJob != nil
	if coreWasBusy {
		ce.totalTimeExecuting += timeSinceLastEvent
	}
	if finalCalc {
		ce.utilization = ce.totalTimeExecuting / deadline
	}
}

func (ce *Exe) nextEventExceedsDeadline(isComponent bool, deadline float64) bool {
	if round((*ce.eq)[0].time) > round(deadline) {
		ce.logging.Logf(ce.currentTime, "Time to advance to is %f. Deadline is %f: %t. Pausing simulation.", (*ce.eq)[0].time, deadline)
		ce.logging.Log(ce.currentTime, "Event queue before pause:\n")
		for _, event := range *ce.eq {
			ce.logging.Logf(ce.currentTime, "\t%s event for %s with time %f", event.eventType, event.job.getName(), event.time)
		}
		if ce.currentJob != nil {
			ce.currentJob.executionTime -= deadline - ce.currentTime
			ce.currentJob.task.addExecution(ce.currentTime, deadline, isComponent)
		}
		ce.prevEvTime = ce.currentTime
		ce.currentTime = deadline
		if !isComponent {
			ce.updateCoreUtilization(true, deadline)
		}
		return true
	}
	return false
}

func (ce *Exe) updateCompletedEventsTimes(isEDF, isRM bool, ev *Event, completedEv *Event) {
	// Increase the execution time for all COMPLETED events with a lower importance and increase execution time for new event for all COMPLETED events with higher importance
	eventsTmp := []*Event{}
	for ce.eq.Len() > 0 {
		eventsTmp = append(eventsTmp, heap.Pop(ce.eq).(*Event))
	}
	for _, event := range eventsTmp {
		isEDFAndLessImportant := isEDF && event.job.deadline > ev.job.deadline
		isRMAndLessImportant := isRM && event.job.getPriority() > ev.job.getPriority()

		if event.eventType == ARRIVAL {
		} else if isEDFAndLessImportant || isRMAndLessImportant {
			event.time += ev.job.executionTime
		} else {
			completedEv.time += event.job.executionTime
		}
		heap.Push(ce.eq, event)
	}
	heap.Push(ce.eq, completedEv)
	ce.logging.Logf(ce.currentTime, "Pushed completed event for %s into the event queue with time %f. It now has length %d.", completedEv.job.getName(), completedEv.time, ce.eq.Len())

}

func (ce *Exe) updateDemandList(ev *Event) {
	ce.component.demandList = append(ce.component.demandList, demand{
		absoluteDeadline: ev.job.deadline,
		wcet:             ev.job.task.wcet * ce.component.core.speedFactor,
	})
}

func (ce *Exe) startNewJob(ev *Event, isRM, isEDF bool) {
	if ce.currentJob == nil {
		ce.logging.Log(ce.currentTime, "No job is currently selected. Switching to new job.")
		ce.currentJob = ev.job
	} else {
		// Check for preemption
		RMPreempt := isRM && ev.job.getPriority() < ce.currentJob.getPriority()
		EDFPreempt := isEDF && ev.job.deadline < ce.currentJob.deadline
		if RMPreempt || EDFPreempt {
			ce.logging.Logf(ce.currentTime, "Preemption is performed. Switching to new job %s.\n", ce.currentJob.getName())
			ce.currentJob = ev.job
		} else {
			ce.logging.Log(ce.currentTime, "Preemption is NOT performed. Keeping current job.")
		}
	}
}

func (ce *Exe) createNextArrivalEvent(isComponent bool) {
	var nextArrivalEvent *Event
	if isComponent {

		// Update response time for task
		responseTime := ce.currentTime - ce.currentJob.arrivalTime
		ce.logging.Logf(ce.currentTime, "Job for task %s just finished. Arrival time was %f. Response time is %f", ce.currentJob.task.taskName, ce.currentJob.arrivalTime, responseTime)
		ce.currentJob.task.UpdateResponseTime(responseTime)

		// Create next job for task
		nextArrivalEvent = &Event{
			job: &Job{
				executionTime: ce.currentJob.task.wcet,
				arrivalTime:   ce.currentJob.task.nextArrivalTime,
				deadline:      ce.currentJob.task.nextArrivalTime + ce.currentJob.task.period,
				task:          ce.currentJob.task,
			},
			time:      math.Max(ce.currentTime, ce.currentJob.task.nextArrivalTime),
			eventType: ARRIVAL,
		}

		// Update the task's nextArrivalTime
		ce.currentJob.task.nextArrivalTime += ce.currentJob.task.period
		ce.currentJob.task.arrivals = append(ce.currentJob.task.arrivals, ce.currentJob.arrivalTime)
	} else {
		ce.logging.Logf(ce.currentTime, "Job for component %s just finished.", ce.currentJob.component.id)
		// Create next job for component
		nextArrivalEvent = &Event{
			job: &Job{
				executionTime: ce.currentJob.component.budget,
				arrivalTime:   ce.currentJob.component.nextArrivalTime,
				deadline:      ce.currentJob.component.nextArrivalTime + ce.currentJob.component.period,
				component:     ce.currentJob.component,
				componentExe:  ce.currentJob.componentExe,
			},
			time:      math.Max(ce.currentTime, ce.currentJob.component.nextArrivalTime),
			eventType: ARRIVAL,
		}
		// Update the component's nextArrivalTime
		ce.currentJob.component.nextArrivalTime += ce.currentJob.component.period
	}
	heap.Push(ce.eq, nextArrivalEvent)
	ce.logging.Logf(ce.currentTime, "Pushed new job for %s that arrives at %f.", ce.currentJob.getName(), nextArrivalEvent.time)

}

func (ce *Exe) decideNextJob() {
	// Check if there is a completion event in the queue, if so then that event's job becomes the current job
	ce.currentJob = nil
	eventsTmp := []*Event{}
	for ce.eq.Len() > 0 {
		eventsTmp = append(eventsTmp, heap.Pop(ce.eq).(*Event))
	}
	for _, event := range eventsTmp {
		if ce.currentJob == nil && event.eventType == COMPLETED {
			ce.currentJob = event.job
		}
		heap.Push(ce.eq, event)
	}
}

func (ce *Exe) updateDemandSum(timeToSkipTo float64) {
	newDemandList := []demand{}
	sort.Slice(ce.component.demandList, func(i, j int) bool {
		return ce.component.demandList[i].absoluteDeadline < ce.component.demandList[j].absoluteDeadline
	})
	for _, demand := range ce.component.demandList {
		if demand.absoluteDeadline <= timeToSkipTo {
			ce.component.totalDemand += demand.wcet
			ce.component.demand = append(ce.component.demand, model.SDPoint{Time: demand.absoluteDeadline, Value: ce.component.totalDemand})
		} else {
			newDemandList = append(newDemandList, demand)
		}
	}
	ce.component.demandList = newDemandList
	ce.component.demand = append(ce.component.demand, model.SDPoint{Time: timeToSkipTo, Value: ce.component.totalDemand})
}

func (ce *Exe) updateCoreSupply(timeToSkipTo float64) {
	// Record the supply when a component starts runing
	ce.currentJob.component.supply = append(ce.currentJob.component.supply, model.SDPoint{Time: ce.currentTime, Value: ce.currentJob.component.totalCoreSupply})
	// Record the supply when a component is paused/finished
	ce.currentJob.component.totalCoreSupply += (timeToSkipTo - ce.currentTime) * ce.core.speedFactor
	ce.currentJob.component.supply = append(ce.currentJob.component.supply, model.SDPoint{Time: timeToSkipTo, Value: ce.currentJob.component.totalCoreSupply})
}

func (ce *Exe) Run(isComponent bool, coreCurrentTime, deadline float64) {
	if isComponent {
		ce.checkIfComponentWasPaused(coreCurrentTime)
	}

	ce.printEventQueue("Event queue after pause\n")

	// Run the simulation until the deadline has been reached
	for {
		if ce.nextEventExceedsDeadline(isComponent, deadline) {
			return
		}

		// Get latest event
		ev := heap.Pop(ce.eq).(*Event)
		ce.logging.Logf(ce.currentTime, "Popped event: %s for %s with time %f. Event queue length is now %d.", ev.eventType, ev.job.getName(), ev.time, ce.eq.Len())

		// Stop simulation if we're about to go back in time
		if round(ev.time) < round(ce.currentTime) {
			msg := fmt.Sprintf("Going backwards, to %f\n", ev.time)
			ce.logging.Log(ce.currentTime, msg)
			panic(msg)
		}

		if ce.currentJob != nil {
			ce.currentJob.executionTime -= ev.time - ce.currentTime
			ce.currentJob.task.addExecution(ce.currentTime, ev.time, isComponent)
		}

		ce.logging.Logf(ce.currentTime, "Advancing time to %f.", ev.time)
		ce.prevEvTime = ce.currentTime
		ce.currentTime = ev.time

		// Update core utilization
		if !isComponent && ce.currentTime != 0.0 {
			ce.updateCoreUtilization(false, deadline)
		}

		// Handle the event
		switch ev.eventType {
		case ARRIVAL:
			isRM := ce.getScheduler() == RM
			isEDF := ce.getScheduler() == EDF

			if isRM && ce.currentJob != nil {
				ce.logging.Logf(ce.currentTime, "New job's priority: %d. Current job's priority: %d", ev.job.getPriority(), ce.currentJob.getPriority())
			} else if isEDF && ce.currentJob != nil {
				ce.logging.Logf(ce.currentTime, "New job's deadline: %f. Current job's deadline: %f", ev.job.deadline, ce.currentJob.deadline)
			}

			// Create COMPLETED event for new job
			completedEv := &Event{
				job:       ev.job,
				time:      ce.currentTime + ev.job.executionTime,
				eventType: COMPLETED,
			}
			ev.job.completedEv = completedEv

			ce.updateCompletedEventsTimes(isEDF, isRM, ev, completedEv)

			if isComponent {
				ce.updateDemandList(ev)
			}

			ce.startNewJob(ev, isRM, isEDF)

		case COMPLETED:
			if isComponent {
				ce.logging.Logf(ce.currentTime, "Current job is %s\n", ce.currentJob.task.taskName)
			}

			ce.createNextArrivalEvent(isComponent)
			ce.decideNextJob()
		}

		timeToSkipTo := (*ce.eq)[0].time
		ce.logging.Logf(ce.currentTime, "Time to skip to is %f. Time skip is %f", timeToSkipTo, timeToSkipTo-ce.currentTime)

		if isComponent {
			ce.updateDemandSum(timeToSkipTo)
		} else {
			if ce.currentJob == nil {
				ce.logging.Log(ce.currentTime, "There are no current job to run\n")
			} else if timeToSkipTo <= ce.currentTime {
				ce.logging.Logf(ce.currentTime, "Time to skip to is %f, so no component can run\n", timeToSkipTo)
			} else if timeToSkipTo > deadline {
				ce.logging.Logf(ce.currentTime, "Time to skip to is %f, stopping core simulation\n", timeToSkipTo)
			} else {
				ce.logging.Logf(ce.currentTime, "Running component %s until %f.", ce.currentJob.component.id, timeToSkipTo)
				ce.currentJob.componentExe.Run(true, ce.currentTime, timeToSkipTo)
				ce.updateCoreSupply(timeToSkipTo)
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

func (exe *Exe) getScheduler() Scheduler {
	if exe.component != nil && exe.core != nil {
		panic("Neither component nor task is nil.")
	} else if exe.component != nil {
		return exe.component.scheduler
	} else if exe.core != nil {
		return exe.core.scheduler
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
