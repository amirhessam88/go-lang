package main

import (
	"fmt"
	"sort"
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

	characterCount := make(map[rune]int)
	for _, char := range poem {
		characterCount[char]++
	}

	// Create a slice of key-value pairs for sorting
	type charFreq struct {
		char  rune
		count int
	}

	var frequencies []charFreq
	for char, count := range characterCount {
		frequencies = append(frequencies, charFreq{char, count})
	}

	// Sort by count in descending order
	sort.Slice(frequencies, func(i, j int) bool {
		return frequencies[i].count > frequencies[j].count
	})

	// Print sorted results with percentage
	totalChars := float64(len(poem))
	for _, freq := range frequencies {
		percentage := float64(freq.count) / totalChars * 100
		charDisplay := string(freq.char)

		// Handle special characters for better display
		switch freq.char {
		case '\n':
			charDisplay = "\\n"
		case '\t':
			charDisplay = "\\t"
		case ' ':
			charDisplay = "space"
		}

		fmt.Printf("%s : %.2f%%\n", charDisplay, percentage)
	}
}
