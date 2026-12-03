package main

import "fmt"

// Videodagi ishga tushirish: oʻrtani int32'da hisoblash. i + j = 3 500 000 000 int32'ga sigʻmaydi
// (eng kattasi 2 147 483 647, GB-1.03): oddiy (i+j)/2 manfiy chiqadi, uint32 orqali surish toʻgʻri.
func main() {
	var i, j int32 = 1_500_000_000, 2_000_000_000
	fmt.Println((i + j) / 2)
	fmt.Println(int32(uint32(i+j) >> 1))
}
