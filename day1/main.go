package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const inputPath = "day1/input"

func readInput(filename string) ([]string, error) {
	input, err := os.ReadFile(filename)
	return strings.Split(strings.TrimSpace(string(input)), "\n"), err
}

func getOccurrences(input []string) map[string]int {
	occurrences := make(map[string]int)

	for _, x := range input {
		if _, exists := occurrences[x]; exists {
			occurrences[x]++
		} else {
			occurrences[x] = 1
		}
	}
	return occurrences
}

func solution(input []string) (part1 int, part2 int) {
	occurrences := getOccurrences(input)

	keys := make([]string, 0, len(occurrences))
	for key := range occurrences {
		keys = append(keys, key)
	}
	slices.SortStableFunc(keys, func(x, y string) int {
		return occurrences[y] - occurrences[x]
	})

	part1 = 1
	part2 = 1
	for i := range 3 {
		x, _ := strconv.Atoi(keys[i])
		part1 *= x

		y, _ := strconv.Atoi(keys[len(keys)-1-i])
		part2 *= y
	}

	return part1, part2
}

func main() {
	dir, err := os.Getwd()

	input, err := readInput(filepath.Join(dir, inputPath))
	if err != nil {
		log.Fatalf("failed to read input: %v", err)
	}

	part1, part2 := solution(input)

	fmt.Printf("Solution Part 1: %v\n", part1)
	fmt.Printf("Solution Part 2: %v\n", part2)
}
