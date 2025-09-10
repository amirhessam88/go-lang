package main

import (
	"fmt"
	"sort"
)

func main() {
	nums := []int{3, 1, 2, 4, 5, 6}
	numbers := make([]int, len(nums))
	copy(numbers, nums)
	sort.Ints(numbers)
	var median float64
	mid := len(numbers) / 2
	if len(numbers)%2 == 0 {
		median = float64(numbers[mid-1]+numbers[mid]) / 2
	} else {
		median = float64(numbers[mid])
	}
	fmt.Println(nums)
	fmt.Println(median)
}
