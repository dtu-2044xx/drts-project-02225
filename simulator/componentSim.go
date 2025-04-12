package main

func (ce *ComponentExe) Run(deadline, coreCurrentTime float64) {
	// Check if the component was paused
	timePaused := coreCurrentTime - ce.currentTime
	if timePaused > 0.0 {
		for _, ev := range ce.eq {
			ev.time += timePaused
		}
	}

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
				if ev.job.task.priority < ce.currentJob.task.priority {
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
			// Update response time for task
			responseTime := ce.currentTime - ce.currentJob.arrivalTime
			ev.job.task.AddResponseTimes(responseTime)
			ce.currentJob = nil
		}

		// Calculate time until next event
		timeSkip := ce.eq[0].time - ce.currentTime

		// Create new events
		timeToSkipTo := ce.currentTime + timeSkip
		eqTmp := ce.eq
		for _, ev := range ce.eq {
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
				// Update the task's nextArrivalTime
				ev.job.task.nextArrivalTime += ev.job.task.period
			}
		}
		ce.eq = eqTmp

		// Check time skip again
		timeSkip = ce.eq[0].time - ce.currentTime

		if ce.currentTime+timeSkip > deadline {
			ce.currentTime = deadline
		}
	}

}
