package main

// isPalindrome — LeetCode 234, O(n) vaqt, O(1) qoʻshimcha xotira:
//  1. fast/slow: fast oxiriga yetganda mid birinchi yarmining oxirgi tugunida (toq n da oʻrta tugunda);
//  2. ikkinchi yarmini reverseList bilan teskari qilamiz;
//  3. ikki yarmini boshidan solishtiramiz;
//  4. ikkinchi yarmini yana teskari qilib, roʻyxatni oʻz holiga qaytaramiz.
func isPalindrome(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return true
	}
	// mid — birinchi yarmining oxirgi tuguni
	mid, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		mid, fast = mid.Next, fast.Next.Next
	}
	second := reverseList(mid.Next)
	ok := true
	for p, q := head, second; q != nil; p, q = p.Next, q.Next {
		if p.Val != q.Val {
			ok = false
			break
		}
	}
	mid.Next = reverseList(second) // roʻyxatni tikladik
	return ok
}
