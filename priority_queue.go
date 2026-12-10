package priorityqueue

type Item interface {
	Priority() int
}

type Ordering[T Item] interface {
	Cmp(a, b T) bool
}

type PriorityQueue[T Item, O Ordering[T]] struct {
	base []T
	ord O
}

func (pq *PriorityQueue[T, O]) Push(item any) {
	pq.base = append(pq.base, item.(T))
}

func (pq PriorityQueue[T, O]) Len() int {
	return len(pq.base)
}

func (pq *PriorityQueue[T, O]) Pop() any {
	n := len(pq.base)
	item := pq.base[n - 1]
	pq.base = pq.base[0:n-1]
	return item
}

func (pq PriorityQueue[T, O]) Less(i, j int) bool {
	return pq.ord.Cmp(pq.base[i], pq.base[j])
}

func (pq PriorityQueue[T, O]) Swap(i, j int) {
	pq.base[i], pq.base[j] = pq.base[j], pq.base[i]
}
