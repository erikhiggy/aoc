package lib

type Queue[T any] struct {
	items []T
}

func (q *Queue[T]) Enqueue(item T) {
	q.items = append(q.items, item)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}

	front := q.items[0]
	q.items[0] = zero
	q.items = q.items[1:]
	return front, true
}

func (q *Queue[T]) IsEmpty() bool {
	return len(q.items) == 0
}
