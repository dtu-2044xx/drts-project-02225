package main

import (
	"container/heap"
)

func (ce *CoreExe) Run(deadline float64) {
	// Run simulation until there are no more events and the deadline has not been reached
	for len(*ce.eq) != 0 && ce.currentTime <= deadline {

		ce.logging.Log(ce.currentTime, "Event queue after pause\n")
		for _, event := range *ce.eq {
			ce.logging.Logf(ce.currentTime, "%s event for %s with time %f", event.eventType, event.job.component.id, event.time)
		}

		// Check if next event's time is after the deadline
		if (*ce.eq)[0].time > deadline {
			ce.currentTime = deadline
			ce.logging.Logf(ce.currentTime, "Next event time is %f deadline is %f, nothing can be completed", (*ce.eq)[0].time, deadline)
			return
		}

		// Get latest event
		ev := heap.Pop(ce.eq).(*Event)
		ce.logging.Logf(ce.currentTime, "Popped event: %s for %s with time %f at time %f. Event queue length is now %d", ev.eventType, ev.job.component.id, ev.time, ce.currentTime, ce.eq.Len())

		// Advance the timer
		ce.currentTime = ev.time
		ce.logging.Logf(ce.currentTime, "Advancing time to %f", ce.currentTime)

		// Handle the event
		switch ev.eventType {
		case ARRIVAL:
			// Add the job to the job queue
			heap.Push(ce.jq, ev.job)
			ce.logging.Logf(ce.currentTime, "Pushed arrived job to queue. Length is now: %d", len(*ce.jq))

			// Check if a job is already running
			if ce.currentJob != nil {
				ce.logging.Log(ce.currentTime, "A job is running, now checking preemption")
				isRM := ce.core.scheduler == RM
				RMPrempt := isRM && ev.job.component.priority < ce.currentJob.component.priority
				isEDF := ce.core.scheduler == EDF
				EDFPrempt := isEDF && ev.job.deadline < ce.currentJob.deadline

				if isRM {
					ce.logging.Logf(ce.currentTime, "New job's priority: %d. Current job's priority: %d", ev.job.component.priority, ce.currentJob.component.priority)
				} else if isEDF {
					ce.logging.Logf(ce.currentTime, "New job's deadline: %f. Current job's deadline: %f", ev.job.deadline, ce.currentJob.deadline)
				}

				// Check for preemption
				if RMPrempt || EDFPrempt {
					ce.logging.Log(ce.currentTime, "Preemption is possible, pausing current job")
					// Reduce the execution time for the job that is being preempted
					eventsTmp := []*Event{}
					for ce.eq.Len() > 0 {
						eventsTmp = append(eventsTmp, heap.Pop(ce.eq).(*Event))
					}
					for _, event := range eventsTmp {
						if event.eventType == COMPLETED && ((isRM && event.job.component.priority > ev.job.component.priority) || (isEDF && event.job.deadline >= ev.job.deadline)) {
							event.time += ev.job.executionTime
						}
						heap.Push(ce.eq, event)
					}
					heap.Push(ce.jq, ce.currentJob)

					// Switch to the new job
					ce.logging.Log(ce.currentTime, "Switching to new job")
					ce.currentJob = ev.job
					ce.lastStartTime = ce.currentTime
					completedEv := &Event{
						job:       ev.job,
						time:      ce.currentTime + ev.job.executionTime,
						eventType: COMPLETED,
					}
					ce.currentJob.completedEv = completedEv
					heap.Push(ce.eq, completedEv)
					ce.logging.Logf(ce.currentTime, "Pushed completed event for %s at time %f. Event queue length is %d", ev.job.component.id, completedEv.time, ce.eq.Len())
				} else {
					// No preemption, so the new job just waits until its turn
					ev.time = ce.currentJob.completedEv.time
					heap.Push(ce.eq, ev)
					ce.logging.Logf(ce.currentTime, "Preemption was not possible. Putting component back in event queue, it has length %d", ce.eq.Len())
					ce.logging.Logf(ce.currentTime, "Pushed arrival event for %s at time %f. Event queue length is %d", ev.job.component.id, ev.time, ce.eq.Len())
				}
			} else { // No job is running, so the new one can start
				ce.logging.Log(ce.currentTime, "No job is running, starting on the new job")
				ce.currentJob = ev.job
				ce.lastStartTime = ce.currentTime
				completedEv := &Event{
					job:       ev.job,
					time:      ce.currentTime + ev.job.executionTime,
					eventType: COMPLETED,
				}
				ce.currentJob.completedEv = completedEv
				heap.Push(ce.eq, completedEv)
				ce.logging.Logf(ce.currentTime, "Pushed completed event for %s at time %f. Event queue length is %d", ce.currentJob.component.id, completedEv.time, ce.eq.Len())
			}

		case COMPLETED:
			ce.currentJob = ev.job
			ce.logging.Logf(ce.currentTime, "Job for component %s just finished at time %f", ev.job.component.id, ce.currentTime)
			// Create next job for component
			nextArrivalEvent := &Event{
				job: &Job{
					executionTime: ce.currentJob.component.budget,
					arrivalTime:   ce.currentJob.component.nextArrivalTime,
					deadline:      ce.currentJob.component.nextArrivalTime + ce.currentJob.component.period,
					component:     ce.currentJob.component,
					componentExe:  ce.currentJob.componentExe,
				},
				time:      ce.currentJob.component.nextArrivalTime,
				eventType: ARRIVAL,
			}
			heap.Push(ce.eq, nextArrivalEvent)
			ce.logging.Logf(ce.currentTime, "Pushed new job for %s that arrives at %f", ev.job.component.id, ev.job.component.nextArrivalTime)
			// Update the component's nextArrivalTime
			ev.job.component.nextArrivalTime += ev.job.component.period
			// The new current job is the next job to be completed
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

		// Calculate time until next event
		timeSkip := (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf(ce.currentTime, "Time skip is %f", timeSkip)

		// Create new events
		timeToSkipTo := ce.currentTime + timeSkip
		eqTmp := []*Event{}
		for _, ev := range *ce.eq {
			// If a component's nextArrivalTime is within the timeskip
			if timeToSkipTo >= ev.job.component.nextArrivalTime {
				// Create the next arrival event
				eqTmp = append(eqTmp, &Event{
					job: &Job{
						executionTime: ev.job.component.budget,
						arrivalTime:   ev.job.component.nextArrivalTime,
						deadline:      ev.job.component.nextArrivalTime + ev.job.component.period,
						component:     ev.job.component,
						componentExe:  ev.job.componentExe,
					},
					time:      ev.job.component.nextArrivalTime,
					eventType: ARRIVAL,
				})
				// Update the component's nextArrivalTime
				ev.job.component.nextArrivalTime += ev.job.component.period
			}
		}

		for _, newEvent := range eqTmp {
			heap.Push(ce.eq, newEvent)
			ce.logging.Logf(ce.currentTime, "Pushed new job for %s that arrives at %f", newEvent.job.component.id, newEvent.job.component.nextArrivalTime)
		}

		// Check if time skip is now less
		timeSkip = (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf(ce.currentTime, "Time skip is now %f", timeSkip)

		if ce.currentJob != nil && timeSkip > 0.0 && timeToSkipTo <= deadline {
			ce.logging.Logf(ce.currentTime, "Running component %s until %f. Core's current time is %f", ce.currentJob.component.id, timeToSkipTo, ce.currentTime)
			ce.currentJob.componentExe.Run(timeToSkipTo, ce.currentTime)
		} else {
			if ce.currentJob == nil {
				ce.logging.Log(ce.currentTime, "There are no current job to run\n")
			} else if timeSkip <= 0.0 {
				ce.logging.Logf(ce.currentTime, "Time skip is %f, therefore no component can run\n", timeSkip)
			} else if timeToSkipTo > deadline {
				ce.logging.Logf(ce.currentTime, "Time to skip to is %f, stopping core simulation\n", timeToSkipTo)
			} else {
				ce.logging.Log(ce.currentTime, "Something unexpected happened if this is printed\n")
			}
		}
	}
}
