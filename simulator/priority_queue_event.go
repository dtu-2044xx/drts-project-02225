package simulator

import (
	"container/heap"
	"math"
)

type PriorityQueueEvent []*Event

func (pq PriorityQueueEvent) Len() int { return len(pq) }

func (pq PriorityQueueEvent) Less(i, j int) bool {
	if round(pq[i].time) < round(pq[j].time) {
		return true
	} else if round(pq[i].time) == round(pq[j].time) {
		return pq[i].eventType == COMPLETED
	} else {
		return false
	}
}
func round(float float64) float64 {
	precision := math.Pow(10, 10)
	return math.Round(precision*float) / precision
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

// Sorts the entire event queue in an inefficient way.
func (pq *PriorityQueueEvent) sort() {
	eventsTmp := []*Event{}
	for pq.Len() > 0 {
		eventsTmp = append(eventsTmp, heap.Pop(pq).(*Event))
	}
	for _, event := range eventsTmp {
		heap.Push(pq, event)
	}
}
