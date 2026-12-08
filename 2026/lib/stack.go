package lib

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}

	idx := len(s.items) - 1
	top := s.items[idx]
	s.items[idx] = zero
	s.items = s.items[0:idx]
	return top, true
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}
