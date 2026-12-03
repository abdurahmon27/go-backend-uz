package main

// LeetCode 622 (Design Circular Queue) kontrakti, Ring[int] ustida.
type MyCircularQueue struct{ r Ring[int] }

func Constructor(k int) MyCircularQueue {
	return MyCircularQueue{r: NewRing[int](k)}
}

func (cq *MyCircularQueue) EnQueue(value int) bool { return cq.r.Push(value) }

func (cq *MyCircularQueue) DeQueue() bool {
	_, ok := cq.r.Pop()
	return ok
}

func (cq *MyCircularQueue) Front() int {
	if x, ok := cq.r.Front(); ok {
		return x
	}
	return -1
}

func (cq *MyCircularQueue) Rear() int {
	if x, ok := cq.r.Back(); ok {
		return x
	}
	return -1
}

func (cq *MyCircularQueue) IsEmpty() bool { return cq.r.Len() == 0 }
func (cq *MyCircularQueue) IsFull() bool  { return cq.r.Len() == cq.r.Cap() }

// SliceQueue — oddiy slice navbat: q = q[1:]. Taqqoslash va xotira tajribasi uchun.
type SliceQueue[T any] struct{ q []T }

func (s *SliceQueue[T]) Push(x T) { s.q = append(s.q, x) }

func (s *SliceQueue[T]) Pop() (T, bool) {
	var zero T
	if len(s.q) == 0 {
		return zero, false
	}
	x := s.q[0]
	s.q = s.q[1:]
	return x, true
}

func (s *SliceQueue[T]) Len() int { return len(s.q) }
