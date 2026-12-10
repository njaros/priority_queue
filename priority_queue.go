package priorityqueue

type Item interface {
	Priority() int
	Cmp(o Item) bool
}

type PriorityQueue[T Item] []T

func (pq *PriorityQueue[T]) Push(item any) {
	*pq = append(*pq, item.(T))
}

func (pq PriorityQueue[T]) Len() int {
	return len(pq)
}

func (pq *PriorityQueue[T]) Pop() any {
	n := len(*pq)
	item := (*pq)[n - 1]
	*pq = (*pq)[0:n-1]
	return item
}

func (pq PriorityQueue[T]) Less(i, j int) bool {
	return pq[i].Cmp(pq[j])
}

func (pq PriorityQueue[T]) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}
