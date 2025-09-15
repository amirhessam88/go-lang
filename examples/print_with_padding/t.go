package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	message := "hello世界"
	width := 12
	// padding := (width - len(message)) / 2
	// Rune --> Character
	padding := (width - utf8.RuneCountInString(message)) / 2

	for i := 0; i < padding; i++ {
		fmt.Print(" ")
	}
	fmt.Println(message)
	for i := 0; i < width; i++ {
		fmt.Print("-")
	}
	fmt.Println()
}
