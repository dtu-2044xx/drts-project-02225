package main

type PriorityQueueRM []*Job

func (pq PriorityQueueRM) Len() int { return len(pq) }

func (pq PriorityQueueRM) Less(i, j int) bool {
	if pq[i].component != nil && pq[j].component != nil {
		return pq[i].component.priority < pq[j].component.priority
	}
	if pq[i].task != nil && pq[j].task != nil {
		return pq[i].task.priority < pq[j].task.priority
	}
	panic("Both component and task are nil.")
}

func (pq PriorityQueueRM) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueueRM) Push(x any) {
	n := len(*pq)
	item := x.(*Job)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueueRM) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}
