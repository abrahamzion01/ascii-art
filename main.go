package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage")
		return
	}
	inputfile := os.Args[1]
	bannerName := "banner/standard.txt"

	if len(os.Args) == 3 {
		banner := os.Args[2]
		if !strings.HasSuffix(banner, ".txt") {
			banner += ".txt"
		}
		bannerName = "banner/" + banner
	}
	text, err := loadBanner(bannerName)
	if err != nil {
		fmt.Println(err)
		return
	}
	result := Render(inputfile, text)
	fmt.Print(result)

}
