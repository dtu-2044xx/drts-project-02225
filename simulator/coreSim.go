package main

import (
	"container/heap"
)

func (ce *CoreExe) Run(deadline float64) {
	// Run simulation until there are no more events and the deadline has not been reached
	for len(*ce.eq) != 0 && ce.currentTime <= deadline {
		// Get latest event
		ev := heap.Pop(ce.eq).(*Event)
		ce.logging.Logf("Popped event: %s for %s with time %f at time %f. Event queue length is now %d", ev.eventType, ev.job.component.id, ev.time, ce.currentTime, ce.eq.Len())

		// Advance the timer
		ce.currentTime = ev.time
		ce.logging.Logf("Advancing time to %f", ce.currentTime)

		// Handle the event
		switch ev.eventType {
		case ARRIVAL:
			// Add the job to the job queue
			heap.Push(ce.jq, ev.job)
			ce.logging.Logf("Pushed arrived job to queue. Length is now: %d", len(*ce.jq))

			// Check if a job is already running
			if ce.currentJob != nil {
				ce.logging.Log("No job is running, now checking preemption")
				isRM := ce.core.scheduler == RM
				RMPrempt := isRM && ev.job.component.priority < ce.currentJob.component.priority
				isEDF := ce.core.scheduler == EDF
				EDFPrempt := isEDF && ev.job.deadline < ev.job.deadline

				if isRM {
					ce.logging.Logf("New job's priority: %d. Current job's priority: %d", ev.job.component.priority, ce.currentJob.component.priority)
				} else if isEDF {
					ce.logging.Logf("New job's deadline: %f. Current job's deadline: %f", ev.job.deadline, ce.currentJob.deadline)
				}

				// Check for preemption
				if RMPrempt || EDFPrempt {
					ce.logging.Log("Preemption is possible, pausing current job")
					// Reduce the execution time for the job that is being preempted
					ce.currentJob.executionTime -= ce.currentTime - ce.lastStartTime
					newCompletedTime := ce.currentTime + ce.currentJob.executionTime + ev.job.executionTime
					ce.eq.update(ce.currentJob.completedEv, newCompletedTime)
					heap.Push(ce.jq, ce.currentJob)

					// Switch to the new job
					ce.logging.Log("Switching to new job")
					ce.currentJob = heap.Pop(ce.jq).(*Job)
					ce.lastStartTime = ce.currentTime
					completedEv := &Event{
						job:       ev.job,
						time:      ce.currentTime + ev.job.executionTime,
						eventType: COMPLETED,
					}
					ce.currentJob.completedEv = completedEv
					heap.Push(ce.eq, completedEv)
					ce.logging.Logf("Pushed completed event for %s at time %f. Event queue length is %d", ev.job.component.id, completedEv.time, ce.eq.Len())
				} else {
					// No preemption, so the new job just waits until its turn
					ev.time = ce.currentJob.completedEv.time
					heap.Push(ce.eq, ev)
					ce.logging.Logf("Pushed completed event for %s at time %f. Event queue length is %d", ev.job.component.id, ev.time, ce.eq.Len())
					ce.logging.Logf("Preemption was not possible. Putting component back in event queue, it has length %d", ce.eq.Len())
				}
			} else { // No job is running, so the new one can start
				ce.logging.Log("No job is running, starting on the new job")
				ce.currentJob = heap.Pop(ce.jq).(*Job)
				ce.lastStartTime = ce.currentTime
				completedEv := &Event{
					job:       ev.job,
					time:      ce.currentTime + ev.job.executionTime,
					eventType: COMPLETED,
				}
				ce.currentJob.completedEv = completedEv
				heap.Push(ce.eq, completedEv)
				ce.logging.Logf("Pushed completed event for %s at time %f. Event queue length is %d", ce.currentJob.component.id, completedEv.time, ce.eq.Len())
			}

		case COMPLETED:
			ce.currentJob = ev.job
			ce.logging.Logf("Job for component %s just finished at time %f", ev.job.component.id, ce.currentTime)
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
			ce.logging.Logf("Pushed new job for %s that arrives at %f", ev.job.component.id, ev.job.component.nextArrivalTime)
			// Update the component's nextArrivalTime
			ev.job.component.nextArrivalTime += ev.job.component.period
			// No job is selected anymore
			ce.currentJob = nil
		}

		// Calculate time until next event
		timeSkip := (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf("Time skip is %f", timeSkip)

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
			ce.logging.Logf("Pushed new job for %s that arrives at %f", newEvent.job.component.id, newEvent.job.component.nextArrivalTime)
		}

		// Check if time skip is now less
		timeSkip = (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf("Time skip is now %f", timeSkip)

		if ce.currentJob != nil && timeSkip > 0.0 {
			ce.logging.Logf("Running component %s until %f. Core's current time is %f", ce.currentJob.component.id, timeToSkipTo, ce.currentTime)
			ce.currentJob.componentExe.Run(timeToSkipTo, ce.currentTime)
		}
	}
}
