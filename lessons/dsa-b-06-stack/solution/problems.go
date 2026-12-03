package main

// LeetCode 20. ASCII qavslar; bo'sh stringni ham to'g'ri deb qabul qilamiz.
func isValid(s string) bool {
	var open Stack[byte]
	for i := range len(s) {
		c := s[i]
		switch c {
		case '(', '[', '{':
			open.Push(c)
		default:
			x, ok := open.Pop()
			if !ok || c == ')' && x != '(' || c == ']' && x != '[' || c == '}' && x != '{' {
				return false
			}
			if c != ')' && c != ']' && c != '}' {
				return false
			}
		}
	}
	return open.Len() == 0
}

// LeetCode 155. Har qatlam qiymat va shu joygacha minimumni saqlaydi.
type entry struct{ value, minimum int }
type MinStack struct{ items Stack[entry] }

// Asl masalada jami chaqiruv <= 30000; shu limitda append o'smaydi.
func Constructor() MinStack { return MinStack{items: Stack[entry]{data: make([]entry, 0, 30000)}} }
func (s *MinStack) Push(val int) {
	m := val
	if top, ok := s.items.Peek(); ok && top.minimum < m {
		m = top.minimum
	}
	s.items.Push(entry{val, m})
}
func (s *MinStack) Pop()        { s.items.Pop() }
func (s *MinStack) Top() int    { top, _ := s.items.Peek(); return top.value }
func (s *MinStack) GetMin() int { top, _ := s.items.Peek(); return top.minimum }

// Oracle: har kundan o'ngga, birinchi qat'iy issiqroq kunni topish.
func dailyBrute(t []int) []int {
	out := make([]int, len(t))
	for i := range t {
		for j := i + 1; j < len(t); j++ {
			if t[j] > t[i] {
				out[i] = j - i
				break
			}
		}
	}
	return out
}

// LeetCode 739. pending ichida hali javobsiz indekslar; haroratlar o'smaydi.
func dailyTemperatures(temperatures []int) []int {
	out := make([]int, len(temperatures))
	pending := make([]int, 0, len(temperatures))
	for i, temp := range temperatures {
		for len(pending) > 0 && temp > temperatures[pending[len(pending)-1]] {
			j := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			out[j] = i - j
		}
		pending = append(pending, i)
	}
	return out
}
