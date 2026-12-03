package main

// calls — fib chaqiruvlari soni. Faqat oʻlchov uchun: LeetCode'ga yuborishda bu qatorni olib tashlang.
var calls int

// fib — LeetCode 509: n-Fibonachchi soni, oddiy rekursiya.
// fib(0) = 0, fib(1) = 1, keyin har biri oldingi ikkitasining yigʻindisi.
func fib(n int) int {
	calls++
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

// fibMemo — oʻsha rekursiya, lekin i ≥ 2 natijalari bir marta hisoblanib, memo'da saqlanadi.
// i ≥ 2 da fib(i) ≥ 1, shuning uchun memo[i] == 0 — «hali hisoblanmagan».
func fibMemo(n int) int {
	memo := make([]int, n+1)
	var dfs func(int) int
	dfs = func(i int) int {
		calls++
		if i < 2 {
			return i
		}
		if memo[i] == 0 {
			memo[i] = dfs(i-1) + dfs(i-2)
		}
		return memo[i]
	}
	return dfs(n)
}
