package priorityqueue

import (
	"container/heap"
	"testing"
)

type fruit struct {
	name string
	cost int
}

func (f fruit) Priority() int {
	return f.cost
}

type ord struct {}

func (o ord) Cmp(a, b fruit) bool {
	return a.Priority() < b.Priority()
}

func Test(t *testing.T) {
	pq := PriorityQueue[fruit, ord]{}
	heap.Push(&pq, fruit{"banana", 3})
	heap.Push(&pq, fruit{"apple", 4})
	heap.Push(&pq, fruit{"fruit of the passion", 13})
	heap.Push(&pq, fruit{"tomato", 1})

	if heap.Pop(&pq) != (fruit{"tomato", 1}) {
		t.Fail()
	}

	if heap.Pop(&pq) != (fruit{"banana", 3}) {
		t.Fail()
	}

	if heap.Pop(&pq) != (fruit{"apple", 4}) {
		t.Fail()
	}

	if heap.Pop(&pq) != (fruit{"fruit of the passion", 13}) {
		t.Fail()
	}

}