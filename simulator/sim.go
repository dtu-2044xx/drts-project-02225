package main

import "container/heap"

func (ce *Exe) Run(isComponent bool, coreCurrentTime, deadline float64) {
	stopRunning := false
	var timePaused float64

	if isComponent {
		// Check if the component was paused
		timePaused = coreCurrentTime - ce.currentTime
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
	ce.logging.Log(ce.currentTime, "Event queue after pause\n")
	for _, event := range *ce.eq {
		if isComponent {
			ce.logging.Logf(ce.currentTime, "%s event for %s with time %f", event.eventType, event.job.task.taskName, event.time)
		} else {
			ce.logging.Logf(ce.currentTime, "%s event for %s with time %f", event.eventType, event.job.component.id, event.time)
		}
	}

	// Run simulation until there are no more events and the deadline has not been reached
	for len(*ce.eq) != 0 && ce.currentTime <= deadline && !stopRunning {

		// Check if next event's time is after the deadline
		if (*ce.eq)[0].time > deadline {
			ce.currentTime = deadline
			ce.logging.Logf(ce.currentTime, "Next event time is %f deadline is %f, nothing can be completed", (*ce.eq)[0].time, deadline)
			return
		}

		// Get latest event
		ev := heap.Pop(ce.eq).(*Event)
		if isComponent {
			ce.logging.Logf(ce.currentTime, "Popped event: %s for %s with time %f at time %f. Event queue length is now %d ", ev.eventType, ev.job.task.taskName, ev.time, ce.currentTime, ce.eq.Len())
		} else {
			ce.logging.Logf(ce.currentTime, "Popped event: %s for %s with time %f at time %f. Event queue length is now %d", ev.eventType, ev.job.component.id, ev.time, ce.currentTime, ce.eq.Len())
		}

		// Advance the timer
		ce.currentTime = ev.time
		ce.logging.Logf(ce.currentTime, "Advancing time to %f", ce.currentTime)

		// Handle the event
		switch ev.eventType {
		case ARRIVAL:
			// Add the job to the job queue
			heap.Push(ce.jq, ev.job)
			if isComponent {
				ce.logging.Logf(ce.currentTime, "Pushed arrived job %s to queue. Length is now: %d", ev.job.task.taskName, len(*ce.jq))
			} else {
				ce.logging.Logf(ce.currentTime, "Pushed arrived job %s to queue. Length is now: %d", ev.job.component.id, len(*ce.jq))
			}

			// Check if a job is already running
			if ce.currentJob != nil {
				ce.logging.Log(ce.currentTime, "A job is running, now checking preemption")
				var isRM, RMPrempt bool
				var isEDF, EDFPrempt bool

				if isComponent {
					isRM = ce.component.scheduler == RM
					RMPrempt = isRM && ev.job.task.priority < ce.currentJob.task.priority
					isEDF = ce.component.scheduler == EDF
					EDFPrempt = isEDF && ev.job.deadline < ce.currentJob.deadline
				} else {
					isRM = ce.core.scheduler == RM
					RMPrempt = isRM && ev.job.component.priority < ce.currentJob.component.priority
					isEDF = ce.core.scheduler == EDF
					EDFPrempt = isEDF && ev.job.deadline < ce.currentJob.deadline
				}

				if isRM && isComponent {
					ce.logging.Logf(ce.currentTime, "New job's priority: %d. Current job's priority: %d", ev.job.task.priority, ce.currentJob.task.priority)
				} else if isRM && !isComponent {
					ce.logging.Logf(ce.currentTime, "New job's priority: %d. Current job's priority: %d", ev.job.component.priority, ce.currentJob.component.priority)
				} else if isEDF {
					ce.logging.Logf(ce.currentTime, "New job's deadline: %f. Current job's deadline: %f", ev.job.deadline, ce.currentJob.deadline)
				}

				// Check for preemption
				if RMPrempt || EDFPrempt {
					ce.logging.Log(ce.currentTime, "Preemption is possible, pausing current job")
					// Reduce the execution time for all completed events with a lower importance
					eventsTmp := []*Event{}
					for ce.eq.Len() > 0 {
						eventsTmp = append(eventsTmp, heap.Pop(ce.eq).(*Event))
					}
					for _, event := range eventsTmp {
						if isComponent && event.eventType == COMPLETED && ((isRM && event.job.task.priority > ev.job.task.priority) || (isEDF && event.job.deadline >= ev.job.deadline)) {
							event.time += ev.job.executionTime
						} else if !isComponent && event.eventType == COMPLETED && ((isRM && event.job.component.priority > ev.job.component.priority) || (isEDF && event.job.deadline >= ev.job.deadline)) {
							event.time += ev.job.executionTime
						}
						heap.Push(ce.eq, event)
					}
					heap.Push(ce.jq, ce.currentJob)

					// Switch to the new job
					ce.currentJob = ev.job
					if isComponent {
						ce.logging.Logf(ce.currentTime, "Switching to new job %s\n", ce.currentJob.task.taskName)
					} else {
						ce.logging.Logf(ce.currentTime, "Switching to new job %s\n", ce.currentJob.component.id)
					}
					ce.lastStartTime = ce.currentTime
					completedEv := &Event{
						job:       ev.job,
						time:      ce.currentTime + ev.job.executionTime,
						eventType: COMPLETED,
					}
					ce.currentJob.completedEv = completedEv
					heap.Push(ce.eq, completedEv)
					if isComponent {
						ce.logging.Logf(ce.currentTime, "Pushed completed event for %s at time %f in event queue, it has length %d", ce.currentJob.task.taskName, completedEv.time, ce.eq.Len())
					} else {
						ce.logging.Logf(ce.currentTime, "Pushed completed event for %s at time %f. Event queue length is %d", ev.job.component.id, completedEv.time, ce.eq.Len())
					}
				} else {
					// No preemption, so the new job just waits until its turn
					ev.time = ce.currentJob.completedEv.time
					heap.Push(ce.eq, ev)
					if isComponent {
						ce.logging.Logf(ce.currentTime, "Preemption was not possible. Putting task back in event queue, it has length %d and new time is %f", ce.eq.Len(), ev.time)
						ce.logging.Logf(ce.currentTime, "Pushed arrival event for %s at time %f. Event queue length is %d", ev.job.task.taskName, ev.time, ce.eq.Len())
					} else {
						ce.logging.Logf(ce.currentTime, "Preemption was not possible. Putting component back in event queue, it has length %d", ce.eq.Len())
						ce.logging.Logf(ce.currentTime, "Pushed arrival event for %s at time %f. Event queue length is %d", ev.job.component.id, ev.time, ce.eq.Len())
					}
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
				if isComponent {
					ce.logging.Logf(ce.currentTime, "Pushed completed event for %s at time %f in event queue, it has length %d", ce.currentJob.task.taskName, completedEv.time, ce.eq.Len())
				} else {
					ce.logging.Logf(ce.currentTime, "Pushed completed event for %s at time %f. Event queue length is %d", ce.currentJob.component.id, completedEv.time, ce.eq.Len())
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
				ce.logging.Logf(ce.currentTime, "Job for task %s just finished at time %f\nArrival time was %f\nResponse time is %f", ev.job.task.taskName, ce.currentTime, ev.job.arrivalTime, responseTime)
				ev.job.task.UpdateResponseTime(responseTime)

				// Create next job for task
				nextArrivalEvent = &Event{
					job: &Job{
						executionTime: ce.currentJob.task.wcet,
						arrivalTime:   ce.currentJob.task.nextArrivalTime,
						deadline:      ce.currentJob.task.nextArrivalTime + ce.currentJob.task.period,
						task:          ce.currentJob.task,
					},
					time:      ce.currentJob.task.nextArrivalTime,
					eventType: ARRIVAL,
				}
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
					time:      ce.currentJob.component.nextArrivalTime,
					eventType: ARRIVAL,
				}
			}
			heap.Push(ce.eq, nextArrivalEvent)
			if isComponent {
				ce.logging.Logf(ce.currentTime, "Pushed new job for %s that arrives at %f", ev.job.task.taskName, nextArrivalEvent.time)
				// Update the task's nextArrivalTime
				ev.job.task.nextArrivalTime += ev.job.task.period
			} else {
				ce.logging.Logf(ce.currentTime, "Pushed new job for %s that arrives at %f", ev.job.component.id, ev.job.component.nextArrivalTime)
				// Update the component's nextArrivalTime
				ev.job.component.nextArrivalTime += ev.job.component.period
			}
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

		// Calculate time until next event
		timeSkip := (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf(ce.currentTime, "Time skip is %f", timeSkip)

		// Create new arrival events
		timeToSkipTo := ce.currentTime + timeSkip
		eqTmp := []*Event{}
		for _, ev := range *ce.eq {
			if isComponent {
				// If a task's nextArrivalTime is within the timeskip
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
					ce.logging.Logf(ce.currentTime, "Created new job for %s that arrives at %f", ev.job.task.taskName, ev.job.task.nextArrivalTime)
					// Update the task's nextArrivalTime
					ev.job.task.nextArrivalTime += ev.job.task.period
				}
			} else {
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
		}

		for _, newEvent := range eqTmp {
			heap.Push(ce.eq, newEvent)
			if isComponent {
				ce.logging.Logf(ce.currentTime, "Pushed new job for %s that arrives at %f", newEvent.job.task.taskName, newEvent.job.task.nextArrivalTime)
			} else {
				ce.logging.Logf(ce.currentTime, "Pushed new job for %s that arrives at %f", newEvent.job.component.id, newEvent.job.component.nextArrivalTime)
			}
		}

		// Check time skip again
		timeSkip = (*ce.eq)[0].time - ce.currentTime
		ce.logging.Logf(ce.currentTime, "Time skip is now %f", timeSkip)

		if isComponent {
			if timeToSkipTo > deadline {
				ce.logging.Logf(ce.currentTime, "Time to skip to is %f\nDeadline is %f. Pausing simulation for component %s", timeToSkipTo, deadline, ce.component.id)
				ce.currentTime = deadline
				stopRunning = true

				ce.logging.Log(ce.currentTime, "Event queue before pause\n")
				for _, event := range *ce.eq {
					ce.logging.Logf(ce.currentTime, "%s event for %s with time %f", event.eventType, event.job.task.taskName, event.time)
				}
			}
		} else {
			if ce.currentJob != nil && timeSkip > 0.0 && timeToSkipTo <= deadline {
				ce.logging.Logf(ce.currentTime, "Running component %s until %f. Core's current time is %f", ce.currentJob.component.id, timeToSkipTo, ce.currentTime)
				ce.currentJob.componentExe.Run(true, ce.currentTime, timeToSkipTo)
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
}
