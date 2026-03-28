package main

import (
	"fmt"
)

func sumOfMultiples(multiple int, limit int) int {
	n := (limit - 1) / multiple
	return multiple * n * (n + 1) / 2
}

func main() {

	limit := 1000
	sum := sumOfMultiples(3, limit) + sumOfMultiples(5, limit) - sumOfMultiples(15, limit)

	fmt.Print(sum)
}
