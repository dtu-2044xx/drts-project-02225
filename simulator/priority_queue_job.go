package main

import "fmt"

type PriorityQueueJob []*Job

func (pq PriorityQueueJob) Len() int { return len(pq) }

func (pq PriorityQueueJob) Less(i, j int) bool {
	scheduler := findScheduler(pq[i])
	if scheduler == "EDF" {
		return lessEDF(pq[i], pq[j])
	} else if scheduler == "RM" {
		return lessRM(pq[i], pq[j])
	} else {
		panic("Missing scheduler option: " + fmt.Sprintf("%v", scheduler))
	}
}

func findScheduler(i *Job) Scheduler {
	if i.component != nil {
		return i.component.core.scheduler
	}
	if i.task != nil {
		return i.task.component.scheduler
	}
	panic("Both component and task are nil.")
}

func lessEDF(i, j *Job) bool {
	return i.deadline < j.deadline
}
func lessRM(i, j *Job) bool {
	if i.component != nil && j.component != nil {
		return i.component.priority < j.component.priority
	}
	if i.task != nil && j.task != nil {
		return i.task.priority < j.task.priority
	}
	panic("Both component and task are nil.")
}

func (pq PriorityQueueJob) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueueJob) Push(x any) {
	n := len(*pq)
	item := x.(*Job)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueueJob) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}
