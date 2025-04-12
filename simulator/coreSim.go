package main

func (ce *CoreExe) Run(deadline float64) {
	// Run simulation until there are no more events and the deadline has not been reached
	for len(ce.eq) != 0 && ce.currentTime <= deadline {
		// Get latest event
		ev := ce.eq.Pop()

		// Advance the timer
		ce.currentTime = ev.time

		// Handle the event
		switch ev.eventType {
		case ARRIVAL:
			// Add the job to the job queue
			ce.jq.Push(ev.job)

			// Check if a job is already running
			if ce.currentJob != nil {
				// Check for preemption (a lower priority value means it has higher priority)
				if ev.job.component.priority < ce.currentJob.component.priority {
					// Reduce the execution time for the job that is being preempted
					ce.currentJob.executionTime -= ce.currentTime - ce.lastStartTime
					newCompletedTime := ce.currentTime + ce.currentJob.executionTime + ev.job.executionTime
					ce.eq.Update(ce.currentJob.completedEv, newCompletedTime)
					ce.jq.Push(ce.currentJob)

					// Switch to the new job
					ce.currentJob = ce.jq.Pop()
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
				ce.currentJob = ce.jq.Pop()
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
		}

		// Calculate time until next event
		timeSkip := ce.eq[0].time - ce.currentTime

		// Create new events
		timeToSkipTo := ce.currentTime + timeSkip
		eqTmp := ce.eq
		for _, ev := range ce.eq {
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
				// Update the component's nextArrivalTime
				ev.job.component.nextArrivalTime += ev.job.component.period
			}
		}
ce.eq = eqTmp

		// Check if time skip is now less
		timeSkip = ce.eq[0].time - ce.currentTime

		if timeSkip > 0.0 {
			ce.currentJob.componentExe.Run(ce.currentTime+timeSkip, ce.currentTime)
		}
	}
}
