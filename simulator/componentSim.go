package main

func (ce *ComponentExe) Run(deadline, coreCurrentTime float64) {
	// Check if the component was paused
	timePaused := coreCurrentTime - ce.currentTime
	if timePaused > 0.0 {
		ce.logging.Logf("Time paused is %f", timePaused)
		for _, ev := range *ce.eq {
			ev.time += timePaused
		}
	}

	// Run simulation until there are no more events and the deadline has not been reached
	for len(*ce.eq) != 0 && ce.currentTime <= deadline {
		// Get latest event
		ev := (ce.eq.Pop()).(*Event)
		ce.logging.Logf("Popped event: %s for %s at time %f", ev.eventType, ev.job.task.taskName, ce.currentTime)

		// Advance the timer
		ce.currentTime = ev.time
		ce.logging.Logf("Advancing time to %f", ce.currentTime)

		// Handle the event
		switch ev.eventType {
		case ARRIVAL:
			// Add the job to the job queue
			ce.jq.Push(ev.job)
			ce.logging.Logf("Pushed arrived job to queue. Length is now: %d", len(*ce.jq))
			// Check if a job is already running
			if ce.currentJob != nil {
				ce.logging.Log("No job is running, now checking preemption")
				ce.logging.Logf("New job's priority: %d\nCurrent job's priority: %d", ev.job.task.priority, ce.currentJob.task.priority)
				// Check for preemption (a lower priority value means it has higher priority)
				if ev.job.task.priority < ce.currentJob.task.priority {
					ce.logging.Log("Preemption is possible, pausing current job")
					// Reduce the execution time for the job that is being preempted
					ce.currentJob.executionTime -= ce.currentTime - ce.lastStartTime
					newCompletedTime := ce.currentTime + ce.currentJob.executionTime + ev.job.executionTime
					ce.eq.update(ce.currentJob.completedEv, newCompletedTime)
					ce.jq.Push(ce.currentJob)

					// Switch to the new job
					ce.logging.Log("Switching to new job")
					ce.currentJob = (ce.jq.Pop()).(*Job)
					ce.lastStartTime = ce.currentTime
					completedEv := &Event{
						job:       ev.job,
						time:      ce.currentTime + ev.job.executionTime,
						eventType: COMPLETED,
					}
					ce.currentJob.completedEv = completedEv
					ce.eq.Push(completedEv)
				}
				// No preemption, so the new job just waits until its turn

			} else { // No job is running, so the new one can start
				ce.logging.Log("No job is running, starting on the new job")
				ce.currentJob = (ce.jq.Pop()).(*Job)
				ce.lastStartTime = ce.currentTime
				completedEv := &Event{
					job:       ev.job,
					time:      ce.currentTime + ev.job.executionTime,
					eventType: COMPLETED,
				}
				ce.currentJob.completedEv = completedEv
				ce.eq.Push(completedEv)
			}

		case COMPLETED:
			// Update response time for task
			responseTime := ce.currentTime - ce.currentJob.arrivalTime
			ce.logging.Logf("Job for task %s just finished at time %f\nArrival time was %f\nResponse time is %f", ev.job.task.taskName, ce.currentTime, ev.job.arrivalTime, responseTime)
			ev.job.task.UpdateResponseTime(responseTime)
			ce.currentJob = nil
		}

		// Calculate time until next event
		timeSkip := (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf("Time skip is %f", timeSkip)

		// Create new arrival events
		timeToSkipTo := ce.currentTime + timeSkip
		eqTmp := ce.eq
		for _, ev := range *ce.eq {
			// If a task's nextArrivalTime is within the timeskip
			if timeToSkipTo >= ev.job.task.nextArrivalTime {
				// Create the next arrival event
				eqTmp.Push(&Event{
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
		ce.eq = eqTmp

		// Check time skip again
		timeSkip = (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf("Time skip is now %f", timeSkip)

		if timeToSkipTo > deadline {
			ce.logging.Logf("Time to skip to is %f\nDeadline is %f\nPausing simulation for component %d", timeToSkipTo, deadline, ce.component.id)
			ce.currentTime = deadline
		}
	}

}
