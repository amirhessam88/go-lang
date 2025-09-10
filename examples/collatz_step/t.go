package main

import "fmt"

// CollatzStep is a function that takes an integer and returns the next number in the Collatz sequence
func CollatzStep(num int) int {
	if num%2 == 0 {
		return num / 2
	}
	return 3*num + 1
}

func main() {
	num := 10
	for num != 1 {
		num = CollatzStep(num)
		fmt.Println(num)
	}
}
