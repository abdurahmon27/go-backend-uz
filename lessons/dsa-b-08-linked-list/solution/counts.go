package main

// floydCounts — detectCycle bilan bir xil yurish, faqat qadamlarni sanaydi:
// k1 — 1-bosqichda slow qadamlari (fast ikki barobar), k2 — 2-bosqichda har pointer qadamlari (μ).
// Jami pointer siljishlari: 3·k1 + 2·k2.
func floydCounts(head *ListNode) (k1, k2 int, start *ListNode) {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
		k1++
		if slow == fast {
			p, m := head, slow
			for p != m {
				p, m = p.Next, m.Next
				k2++
			}
			return k1, k2, p
		}
	}
	return k1, 0, nil
}
