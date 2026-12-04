package main

// meet — fast/slow (Floyd): slow bir qadam, fast ikki qadam yuradi.
// Halqa boʻlsa ular halqa ichida uchrashadi va uchrashgan tugun qaytadi; boʻlmasa fast yoki uning
// Next’i nil boʻlganda nil qaytadi. O(n) vaqt, O(1) qoʻshimcha xotira.
func meet(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
		if slow == fast { // manzillar teng: aynan bitta tugun
			return slow
		}
	}
	return nil
}

// hasCycle — LeetCode 141.
func hasCycle(head *ListNode) bool {
	return meet(head) != nil
}

// detectCycle — LeetCode 142: halqa boshlanadigan tugun, halqa boʻlmasa nil.
// Roʻyxatni oʻzgartirmaydi. Uchrashuvdan keyin biri boshdan, biri uchrashuv joyidan bir
// qadamdan yuradi: μ qadamdan keyin ikkalasi halqa boshida (isbot README da).
func detectCycle(head *ListNode) *ListNode {
	m := meet(head)
	if m == nil {
		return nil
	}
	p := head
	for p != m {
		p, m = p.Next, m.Next
	}
	return p
}

// detectCycleMap — oracle: koʻrilgan tugunlar toʻplami. Birinchi qayta koʻrilgan tugun —
// halqa boshi. O(n) vaqt (oʻrtacha), O(n) qoʻshimcha xotira.
func detectCycleMap(head *ListNode) *ListNode {
	seen := map[*ListNode]bool{}
	for p := head; p != nil; p = p.Next {
		if seen[p] {
			return p
		}
		seen[p] = true
	}
	return nil
}
