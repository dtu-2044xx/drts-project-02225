package main

type PriorityQueueEvent []*Event

func (pq PriorityQueueEvent) Len() int { return len(pq) }

func (pq PriorityQueueEvent) Less(i, j int) bool {
	if pq[i].time < pq[j].time {
		return true
	} else if pq[i].time == pq[j].time {
		return pq[i].eventType == "COMPLETED"
	} else {
		return false
	}
}

func (pq PriorityQueueEvent) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueueEvent) Push(x any) {
	n := len(*pq)
	item := x.(*Event)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueueEvent) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}

func (pq *PriorityQueueEvent) update(event *Event, time float64) {
	event.time = time
}
