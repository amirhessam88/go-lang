package main

import (
	"fmt"
)

func main() {
	total, count := 0, 0
	for i := 1; i <= 100; i++ {
		if i%3 == 0 || i%5 == 0 {
			total += i
			count++
		}
	}
	fmt.Println(float64(total) / float64(count))
}
