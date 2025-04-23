package main

import (
	"container/heap"
)

func (ce *ComponentExe) Run(deadline, coreCurrentTime float64) {
	stopRunning := false

	// Check if the component was paused
	timePaused := coreCurrentTime - ce.currentTime
	if timePaused > 0.0 {
		ce.logging.Logf("Time paused is %f", timePaused)
		for _, ev := range *ce.eq {
			ev.time += timePaused
		}
	}

	// Run simulation until there are no more events and the deadline has not been reached
	for len(*ce.eq) != 0 && ce.currentTime <= deadline && !stopRunning {
		// Get latest event
		ev := heap.Pop(ce.eq).(*Event)
		ce.logging.Logf("Popped event: %s for %s with time %f at time %f", ev.eventType, ev.job.task.taskName, ev.time, ce.currentTime)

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
				ce.logging.Log("A job is running, now checking preemption")

				isRM := ce.component.scheduler == RM
				RMPrempt := isRM && ev.job.task.priority < ce.currentJob.task.priority
				isEDF := ce.component.scheduler == EDF
				EDFPrempt := isEDF && ev.job.deadline < ce.currentJob.deadline

				if isRM {
					ce.logging.Logf("New job's priority: %d. Current job's priority: %d", ev.job.task.priority, ce.currentJob.task.priority)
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
				} else {
					// No preemption, so the new job just waits until its turn
					ev.time = ce.currentJob.completedEv.time
					heap.Push(ce.eq, ev)
					ce.logging.Logf("Preemption was not possible. Putting task back in event queue, it has length %d and new time is %f", ce.eq.Len(), ev.time)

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
				ce.logging.Logf("Pushed completed event for %s in event queue, it has length %d", ce.currentJob.task.taskName, ce.eq.Len())
			}

		case COMPLETED:
			ce.currentJob = ev.job
			// Update response time for task
			responseTime := ce.currentTime - ce.currentJob.arrivalTime
			ce.logging.Logf("Job for task %s just finished at time %f\nArrival time was %f\nResponse time is %f", ev.job.task.taskName, ce.currentTime, ev.job.arrivalTime, responseTime)
			ev.job.task.UpdateResponseTime(responseTime)

			// Create next job for task
			nextArrivalEvent := &Event{
				job: &Job{
					executionTime: ce.currentJob.task.wcet,
					arrivalTime:   ce.currentJob.task.nextArrivalTime,
					deadline:      ce.currentJob.task.nextArrivalTime + ce.currentJob.task.period,
					task:          ce.currentJob.task,
				},
				time:      ce.currentJob.task.nextArrivalTime,
				eventType: ARRIVAL,
			}
			heap.Push(ce.eq, nextArrivalEvent)
			ce.logging.Logf("Created new job for %s that arrives at %f", ev.job.task.taskName, ev.job.task.nextArrivalTime)
			// Update the task's nextArrivalTime
			ev.job.task.nextArrivalTime += ev.job.task.period
			// No job is selected anymore
			ce.currentJob = nil
		}

		// Calculate time until next event
		timeSkip := (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf("Time skip is %f", timeSkip)

		// Create new arrival events
		timeToSkipTo := ce.currentTime + timeSkip
		eqTmp := []*Event{}
		for _, ev := range *ce.eq {
			// If a task's nextArrivalTime is within the timeskip¨
			if timeToSkipTo >= ev.job.task.nextArrivalTime {
				// Create the next arrival event
				eqTmp = append(eqTmp, &Event{
					job: &Job{
						executionTime: ev.job.task.wcet,
						arrivalTime:   ev.job.task.nextArrivalTime,
						deadline:      ev.job.task.nextArrivalTime + ev.job.task.period,
						task:          ev.job.task,
					},
					time:      ev.job.task.nextArrivalTime,
					eventType: ARRIVAL,
				})
				ce.logging.Logf("Created new job for %s that arrives at %f", ev.job.task.taskName, ev.job.task.nextArrivalTime)
				// Update the task's nextArrivalTime
				ev.job.task.nextArrivalTime += ev.job.task.period
			}
		}

		for _, newEvent := range eqTmp {
			heap.Push(ce.eq, newEvent)
		}

		// Check time skip again
		timeSkip = (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf("Time skip is now %f", timeSkip)

		if timeToSkipTo > deadline {
			ce.logging.Logf("Time to skip to is %f\nDeadline is %f. Pausing simulation for component %s", timeToSkipTo, deadline, ce.component.id)
			ce.currentTime = deadline
			stopRunning = true
		}
	}
}
