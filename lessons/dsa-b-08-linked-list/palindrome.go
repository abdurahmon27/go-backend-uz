package main

// isPalindrome — LeetCode 234: roʻyxat oldindan va orqadan bir xil oʻqiladimi?
//
// STARTER: javobi toʻgʻri, lekin qiymatlarni slice'ga koʻchiradi — O(n) qoʻshimcha xotira.
// TASK.md: O(1) qoʻshimcha xotira bilan qayta yozing (0 ta xotira ajratish) va roʻyxatni
// oʻzgarmagan holda qaytaring.
func isPalindrome(head *ListNode) bool {
	var vals []int
	for p := head; p != nil; p = p.Next {
		vals = append(vals, p.Val)
	}
	for i, j := 0, len(vals)-1; i < j; i, j = i+1, j-1 {
		if vals[i] != vals[j] {
			return false
		}
	}
	return true
}
