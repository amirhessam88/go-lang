package main

import (
	"fmt"
	"strings"
)

func main() {
	poem := `
hose who don't feel this Love
pulling them like a river,
those who don't drink dawn
like a cup of spring water
or take sunset like supper,
those who don't want to change,
let them sleep
`
	words := strings.Fields(poem)
	wordCount := make(map[string]int)
	maxCount := 0
	for _, word := range words {
		wordCount[word]++
		if wordCount[word] > maxCount {
			maxCount = wordCount[word]
		}
	}
	for word, count := range wordCount {
		if count == maxCount {
			fmt.Println(word, count)
		}
	}
}
