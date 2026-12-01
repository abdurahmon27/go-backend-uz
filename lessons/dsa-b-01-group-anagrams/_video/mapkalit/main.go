package main

import "fmt"

// Videodagi xato: map[rune]int'ni map kaliti qilish. Kompilyatsiya boʻlmaydi:
// map kaliti comparable boʻlishi shart, map esa comparable emas.
func main() {
	groups := map[map[rune]int][]string{}
	fmt.Println(groups)
}
