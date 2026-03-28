package main

import (
	"fmt"
)

func main() {

	sum := 0
	limit := 4000000
	prev_1 := 1
	prev_2 := 2

	for prev_2 < limit {
		prev_2 = prev_2 + prev_1
		prev_1 = prev_2 - prev_1
		if (prev_2 & 0x01 == 0) {
			sum += prev_2
		}
	}

	fmt.Print(sum + 2)
}
