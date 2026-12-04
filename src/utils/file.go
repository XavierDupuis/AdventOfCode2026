package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ReadLines[T any](path string, parse func(string) (T, error)) ([]T, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var result []T
	scanner := bufio.NewScanner(file)

	for line := 1; scanner.Scan(); line++ {
		value, err := parse(strings.TrimSpace(scanner.Text()))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		result = append(result, value)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
