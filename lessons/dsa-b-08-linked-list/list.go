package main

// ListNode — LeetCode bergan tur (206, 141, 142, 234): qiymat va keyingi tugunning manzili.
// Next nil boʻlsa, roʻyxat shu yerda tugaydi. 64 bitli mashinada tugun 16 bayt.
type ListNode struct {
	Val  int
	Next *ListNode
}

// reverseList — LeetCode 206. Strelkalarni teskari buradi va yangi boshni qaytaradi.
// O(n) vaqt, O(1) qoʻshimcha xotira: yangi tugun yaratilmaydi.
func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	cur := head
	for cur != nil {
		next := cur.Next // keyingisini saqlaymiz
		cur.Next = prev  // strelkani orqaga buramiz
		prev, cur = cur, next
	}
	return prev
}

// badReverse — ataylab xato (darsdagi «keng tarqalgan xato»): keyingisini saqlamasdan strelkani
// buradi, shuning uchun cur.Next endi prev ni koʻrsatadi va roʻyxatning qolgani yoʻqoladi.
func badReverse(head *ListNode) *ListNode {
	var prev *ListNode
	cur := head
	for cur != nil {
		cur.Next = prev
		prev, cur = cur, cur.Next
	}
	return prev
}
