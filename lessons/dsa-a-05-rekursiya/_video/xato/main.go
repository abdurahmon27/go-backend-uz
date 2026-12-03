// xato: closure oʻzini := bilan eʼlon qilingan qatorda chaqira olmaydi.
package main

import "fmt"

func main() {
	memo := make([]int, 41)
	dfs := func(i int) int {
		if i < 2 {
			return i
		}
		if memo[i] == 0 {
			memo[i] = dfs(i-1) + dfs(i-2)
		}
		return memo[i]
	}
	fmt.Println(dfs(40))
}
