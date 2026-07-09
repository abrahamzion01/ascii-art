package main

import "strings"

func Render(text string, banner []string) string {
	var result strings.Builder

	for _, word := range strings.Split(text, "\\n") {
		if word == "" {
			result.WriteString("\n")
			continue
		}
		for row := 0; row < 8; row++ {
			for _, ch := range word {
				index := (int(ch) - 32) * 9
				result.WriteString(banner[index+row])
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}
