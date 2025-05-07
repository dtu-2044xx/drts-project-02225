package main

import (
	"container/heap"
	"math"
	"sort"

	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

func (ce *Exe) Run(isComponent bool, coreCurrentTime, deadline float64) {
	if isComponent {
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
		}
	}

	// Print event queue
	ce.logging.Log(ce.currentTime, "Event queue after pause:\n")
	for _, event := range *ce.eq {
		ce.logging.Logf(ce.currentTime, "\t%s event for %s with time %f", event.eventType, getName(event.job, isComponent), event.time)
	}

	// Run simulation until there are no more events and the deadline has not been reached
	for len(*ce.eq) != 0 && ce.currentTime <= deadline {

		// Check if next event's time is after the deadline
		if (*ce.eq)[0].time > deadline {
			ce.prevEvTime = ce.currentTime
			ce.currentTime = deadline
			ce.logging.Logf(ce.currentTime, "Next event time is %f deadline is %f, nothing can be completed", (*ce.eq)[0].time, deadline)
			if !isComponent {
				timeSinceLastEvent := ce.currentTime - ce.prevEvTime
				coreWasBusy := ce.currentJob != nil
				if coreWasBusy {
					ce.totalTimeExecuting += timeSinceLastEvent
				}
			}
			return
		}

		// Get latest event
		ev := heap.Pop(ce.eq).(*Event)
		ce.logging.Logf(ce.currentTime, "Popped event: %s for %s with time %f at time %f. Event queue length is now %d.", ev.eventType, getName(ev.job, isComponent), ev.time, ce.currentTime, ce.eq.Len())

		// Advance the timer
		if ev.time < ce.currentTime {
			ce.logging.Logf(ce.currentTime, "Going backwards, from %f to %f\n", ce.currentTime, ev.time)
		}
		ce.prevEvTime = ce.currentTime
		ce.currentTime = ev.time
		ce.logging.Logf(ce.currentTime, "Advancing time to %f", ce.currentTime)

		// Update core utilization
		if !isComponent && ce.currentTime != 0.0 {
			timeSinceLastEvent := ce.currentTime - ce.prevEvTime
			coreWasBusy := ce.currentJob != nil
			if coreWasBusy {
				ce.totalTimeExecuting += timeSinceLastEvent
			}
		}

		// Handle the event
		switch ev.eventType {
		case ARRIVAL:
			// Check if a job is already running
			if ce.currentJob != nil {
				ce.logging.Log(ce.currentTime, "A job is running, now checking preemption")
				var isRM, RMPreempt bool
				var isEDF, EDFPreempt bool

				if isComponent {
					isRM = ce.component.scheduler == RM
					RMPreempt = isRM && ev.job.task.priority < ce.currentJob.task.priority
					isEDF = ce.component.scheduler == EDF
					EDFPreempt = isEDF && ev.job.deadline < ce.currentJob.deadline
				} else {
					isRM = ce.core.scheduler == RM
					RMPreempt = isRM && ev.job.component.priority < ce.currentJob.component.priority
					isEDF = ce.core.scheduler == EDF
					EDFPreempt = isEDF && ev.job.deadline < ce.currentJob.deadline
				}

				if isRM && isComponent {
					ce.logging.Logf(ce.currentTime, "New job's priority: %d. Current job's priority: %d", ev.job.task.priority, ce.currentJob.task.priority)
				} else if isRM && !isComponent {
					ce.logging.Logf(ce.currentTime, "New job's priority: %d. Current job's priority: %d", ev.job.component.priority, ce.currentJob.component.priority)
				} else if isEDF {
					ce.logging.Logf(ce.currentTime, "New job's deadline: %f. Current job's deadline: %f", ev.job.deadline, ce.currentJob.deadline)
				}

				// Check for preemption
				if RMPreempt || EDFPreempt {
					ce.logging.Log(ce.currentTime, "Preemption is performed. Pausing current job.")
					// Increase the execution time for all completed events with a lower importance
					eventsTmp := []*Event{}
					for ce.eq.Len() > 0 {
						eventsTmp = append(eventsTmp, heap.Pop(ce.eq).(*Event))
					}
					for _, event := range eventsTmp {
						isCompleted := event.eventType == COMPLETED
						isEDFAndHigherDeadline := isEDF && event.job.deadline >= ev.job.deadline
						isRMComponentAndLessImportant := isRM && isComponent && event.job.task.priority > ev.job.task.priority
						isRMCoreAndLessImportant := isRM && !isComponent && event.job.component.priority > ev.job.component.priority
						if isCompleted && (isEDFAndHigherDeadline || isRMComponentAndLessImportant || isRMCoreAndLessImportant) {
							event.time += ev.job.executionTime
						}
						heap.Push(ce.eq, event)
					}

					// Switch to the new job
					ce.currentJob = ev.job
					ce.logging.Logf(ce.currentTime, "Switching to new job %s.\n", getName(ce.currentJob, isComponent))
					completedEv := &Event{
						job:       ev.job,
						time:      ce.currentTime + ev.job.executionTime,
						eventType: COMPLETED,
					}
					ce.currentJob.completedEv = completedEv
					heap.Push(ce.eq, completedEv)
					ce.logging.Logf(ce.currentTime, "Pushed completed event for %s into the event queue with time %f. It now has length %d.", getName(ce.currentJob, isComponent), completedEv.time, ce.eq.Len())
					if isComponent {
						ce.component.demandList = append(ce.component.demandList, demand{
							absoluteDeadline: ev.job.deadline,
							wcet:             ev.job.task.wcet * ce.component.core.speedFactor,
						})
					}
				} else {
					// No preemption, so the new job just waits until its turn
					ev.time = ce.currentJob.completedEv.time
					heap.Push(ce.eq, ev)
					ce.logging.Logf(ce.currentTime, "Preemption is not performed. The arrival event for %s was put back into the event queue with time %f. Event queue length now is %d.", getName(ev.job, isComponent), ev.time, ce.eq.Len())
				}
			} else { // No job is running, so the new one can start
				ce.logging.Log(ce.currentTime, "No job is running, starting on the new job")
				ce.currentJob = ev.job
				completedEv := &Event{
					job:       ev.job,
					time:      ce.currentTime + ev.job.executionTime,
					eventType: COMPLETED,
				}
				ce.currentJob.completedEv = completedEv
				heap.Push(ce.eq, completedEv)
				ce.logging.Logf(ce.currentTime, "Pushed completed event for %s into the event queue with time %f. It now has length %d.", getName(ce.currentJob, isComponent), completedEv.time, ce.eq.Len())
				if isComponent {
					ce.component.demandList = append(ce.component.demandList, demand{
						absoluteDeadline: ev.job.deadline,
						wcet:             ev.job.task.wcet * ce.component.core.speedFactor,
					})
				}
			}

		case COMPLETED:
			if isComponent {
				if ce.currentJob == nil {
					ce.logging.Log(ce.currentTime, "Current job is null")
				} else {
					ce.logging.Logf(ce.currentTime, "Current job is %s\n", ce.currentJob.task.taskName)
				}
			}
			ce.currentJob = ev.job
			var nextArrivalEvent *Event
			if isComponent {
				// Update response time for task
				responseTime := ce.currentTime - ce.currentJob.arrivalTime
				ce.logging.Logf(ce.currentTime, "Job for task %s just finished at time %f. Arrival time was %f. Response time is %f", ev.job.task.taskName, ce.currentTime, ev.job.arrivalTime, responseTime)
				ev.job.task.UpdateResponseTime(responseTime)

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
				ev.job.task.nextArrivalTime += ev.job.task.period
			} else {
				ce.logging.Logf(ce.currentTime, "Job for component %s just finished at time %f", ev.job.component.id, ce.currentTime)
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
				ev.job.component.nextArrivalTime += ev.job.component.period
			}
			heap.Push(ce.eq, nextArrivalEvent)
			ce.logging.Logf(ce.currentTime, "Pushed new job for %s that arrives at %f.", getName(ev.job, isComponent), nextArrivalEvent.time)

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

		timeToSkipTo := (*ce.eq)[0].time
		ce.logging.Logf(ce.currentTime, "Time to skip to is %f. Current time is %f. Time skip is %f", timeToSkipTo, ce.currentTime, timeToSkipTo-ce.currentTime)

		if isComponent {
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
			if timeToSkipTo > deadline {
				ce.logging.Logf(ce.currentTime, "Time to skip to is %f. Deadline is %f. Pausing simulation for component %s.", timeToSkipTo, deadline, ce.component.id)
				ce.logging.Log(ce.currentTime, "Event queue before pause:\n")
				for _, event := range *ce.eq {
					ce.logging.Logf(ce.currentTime, "\t%s event for %s with time %f", event.eventType, event.job.task.taskName, event.time)
				}

				ce.currentTime = deadline
				return
			}
		} else if !isComponent {
			if ce.currentJob == nil {
				ce.logging.Log(ce.currentTime, "There are no current job to run\n")
			} else if timeToSkipTo <= ce.currentTime {
				ce.logging.Logf(ce.currentTime, "Time to skip to is %f and current time is %f, so no component can run\n", timeToSkipTo, ce.currentTime)
			} else if timeToSkipTo > deadline {
				ce.logging.Logf(ce.currentTime, "Time to skip to is %f, stopping core simulation\n", timeToSkipTo)
			} else {
				ce.logging.Logf(ce.currentTime, "Running component %s until %f. Core's current time is %f", ce.currentJob.component.id, timeToSkipTo, ce.currentTime)

				// Record the supply when a component starts runing
				ce.currentJob.component.supply = append(ce.currentJob.component.supply, model.SDPoint{Time: ce.currentTime, Value: ce.currentJob.component.totalCoreSupply})

				// Run the component
				ce.currentJob.componentExe.Run(true, ce.currentTime, timeToSkipTo)

				// Record the supply when a component is paused/finished
				ce.currentJob.component.totalCoreSupply += (timeToSkipTo - ce.currentTime) * ce.core.speedFactor
				ce.currentJob.component.supply = append(ce.currentJob.component.supply, model.SDPoint{Time: timeToSkipTo, Value: ce.currentJob.component.totalCoreSupply})
			}
		}
	}
}

func getName(job *Job, isComponent bool) string {
	if isComponent {
		return job.task.taskName
	} else {
		return job.component.id
	}
}
