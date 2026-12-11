package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

var distances = map[rune]int{
	'r': 6,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func totalDistance(input string) int {
	out := 0
	currentPos := 'r'

	for _, r := range input {
		distance := distances[r] - distances[currentPos]
		if distance <= 0 {
			distance += 6
		}
		out += distance
		currentPos = r
	}
	return out
}

func longestDistance(input string) int {
	options := make(map[rune]int)
	for _, r := range input {
		options[r]++
	}

	keys := make([]rune, len(distances))
	for k := range distances {
		keys = append(keys, k)
	}
	slices.SortStableFunc(keys, func(a, b rune) int {
		return distances[b] - distances[a]
	})

	var newInputBuilder strings.Builder
	for _, k := range keys {
		newInputBuilder.WriteString(strings.Repeat(string(k), options[k]))
	}
	newInput := newInputBuilder.String()

	return totalDistance(newInput)
}

func main() {
	input, err := os.ReadFile("day2/input")
	if err != nil {
		log.Fatalf("failed to read input: %v", err)
	}
	inputStr := strings.TrimSpace(string(input))
	fmt.Println("Solution part 1: ", totalDistance(inputStr))
	fmt.Println("Solution part 2: ", longestDistance(inputStr))
}
