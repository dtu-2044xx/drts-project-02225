package main

type PriorityQueueEDF []*Job

func (pq PriorityQueueEDF) Len() int { return len(pq) }

func (pq PriorityQueueEDF) Less(i, j int) bool {
	return pq[i].deadline < pq[j].deadline
}

func (pq PriorityQueueEDF) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueueEDF) Push(x any) {
	n := len(*pq)
	item := x.(*Job)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueueEDF) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}
