package main

import (
	"fmt"
	"strings"
)

func FirstNonRepeating(str string) string {
	if len(str) == 0 {
		return ""
	}

	lowerStr := strings.ToLower(str)
	frequency := make(map[rune]int)

	for _, char := range lowerStr {
		frequency[char]++
	}

	for i, char := range lowerStr {
		if frequency[char] == 1 {
			return string(str[i])
		}
	}
	return ""
}

func main() {
	input := "stress"
	fmt.Println(FirstNonRepeating(input))
}
