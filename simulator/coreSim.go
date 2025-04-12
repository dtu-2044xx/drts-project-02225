package main

func (ce *CoreExe) Run(deadline float64) {
	// Run simulation until there are no more events and the deadline has not been reached
	for len(*ce.eq) != 0 && ce.currentTime <= deadline {
		// Get latest event
		ev := (ce.eq.Pop()).(*Event)
		ce.logging.Logf("Popped event: %s for %s at time %f", ev.eventType, ev.job.component.id, ce.currentTime)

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
				ce.logging.Logf("New job's priority: %d\nCurrent job's priority: %d", ev.job.component.priority, ce.currentJob.component.priority)
				// Check for preemption (a lower priority value means it has higher priority)
				if ev.job.component.priority < ce.currentJob.component.priority {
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
			ce.currentJob = nil
			ce.logging.Logf("Job for component %s just finished at time %f", ev.job.component.id, ce.currentTime)
		}

		// Calculate time until next event
		timeSkip := (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf("Time skip is %f", timeSkip)

		// Create new events
		timeToSkipTo := ce.currentTime + timeSkip
		eqTmp := ce.eq
		for _, ev := range *ce.eq {
			// If a component's nextArrivalTime is within the timeskip
			if timeToSkipTo >= ev.job.component.nextArrivalTime {
				// Create the next arrival event
				eqTmp.Push(&Event{
					job: &Job{
						executionTime: ev.job.component.budget,
						arrivalTime:   ev.job.component.nextArrivalTime,
						deadline:      ev.job.component.nextArrivalTime + ev.job.component.period,
						component:     ev.job.component,
					},
					time:      ev.job.component.nextArrivalTime,
					eventType: ARRIVAL,
				})
				ce.logging.Logf("Created new job for %s that arrives at %f", ev.job.component.id, ev.job.component.nextArrivalTime)
				// Update the component's nextArrivalTime
				ev.job.component.nextArrivalTime += ev.job.component.period
			}
		}
		ce.eq = eqTmp

		// Check if time skip is now less
		timeSkip = (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf("Time skip is now %f", timeSkip)

		if timeSkip > 0.0 {
			ce.logging.Logf("Running component %s until %f\nCore's current time is %f", ce.currentJob.component.id, timeToSkipTo, ce.currentTime)
			ce.currentJob.componentExe.Run(timeToSkipTo, ce.currentTime)
		}
	}
}
