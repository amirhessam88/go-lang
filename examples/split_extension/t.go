package main

import (
	"fmt"
	"strings"
)

func SplitExtension(s string) (string, string) {
	lastIndex := strings.LastIndex(s, ".")
	if lastIndex == -1 {
		return s, ""
	}
	return s[:lastIndex], s[lastIndex:]
}

func main() {
	name, extension := SplitExtension("foo.txt")
	fmt.Printf("name: %s, extension: %s\n", name, extension)
}
