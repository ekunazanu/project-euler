package main

import (
	"fmt"
)

func main() {

	sum := 0
	total_squares := 274000;

	for i := 1; i < total_squares; i += 2 {
		sum += i * i;
	}

	fmt.Print(sum)
}
