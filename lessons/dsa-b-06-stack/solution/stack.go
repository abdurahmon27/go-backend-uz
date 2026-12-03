package main

// Stack nol qiymatidan ishlaydi. Nusxalab ishlatmang: slice backing array umumiy.
type Stack[T any] struct{ data []T }

func (s *Stack[T]) Push(x T) { s.data = append(s.data, x) }
func (s *Stack[T]) Len() int { return len(s.data) }
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.data) == 0 {
		var zero T
		return zero, false
	}
	return s.data[len(s.data)-1], true
}
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.data) == 0 {
		var zero T
		return zero, false
	}
	i := len(s.data) - 1
	x := s.data[i]
	var zero T
	s.data[i] = zero // Pointer bo'lsa nil: backing array eski obyektni saqlamaydi.
	s.data = s.data[:i]
	return x, true
}

// Faqat xato tajribasi: caller sarlavhasini o'zgartirmaydi.
type BadStack[T any] struct{ data []T }

func (s BadStack[T]) Push(x T) { s.data = append(s.data, x) }
