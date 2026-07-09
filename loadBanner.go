package main

import (
	"errors"
	"os"
	"strings"
)

func loadBanner(file string) ([]string, error) {
	result := []string{}
	data, err := os.ReadFile(file)
	if err != nil {
		return result, err
	}
	if len(data) == 0 {
		return result, errors.New("empty banner")
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) < 855 {
		return result, errors.New("incomplete banner")
	}
	return lines, nil
}
