package main

import (
	"testing"
)

const (
	testInputPath = "test_input"
	part1Answer   = 186276
	part2Answer   = 193050
)

func TestDay1(t *testing.T) {
	input, err := readInput(testInputPath)
	if err != nil {
		t.Fatalf("failed to read test input: %v", err)
	}

	part1, part2 := solution(input)
	if part1 != part1Answer {
		t.Fatalf("wrong answer; got %v, want %v", part1, part1Answer)
	}
	if part2 != part2Answer {
		t.Fatalf("wrong answer; got %v, want %v", part2, part2Answer)
	}
}
