// json: encoding/json ichma-ich qavatlar sonini 10 000 bilan cheklaydi (stack toʻlmasin).
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func main() {
	for _, d := range []int{10000, 10001} {
		s := strings.Repeat("[", d) + strings.Repeat("]", d)
		var v any
		fmt.Println(d, json.Unmarshal([]byte(s), &v))
	}
}
