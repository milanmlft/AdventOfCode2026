package main

import "testing"

func TestDay2Part1(t *testing.T) {
	cases := []struct {
		input string
		want  int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range cases {
		t.Run(tt.input, func(t *testing.T) {
			got := totalDistance(tt.input)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDay2Part2(t *testing.T) {
	cases := []struct {
		input string
		want  int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for _, tt := range cases {
		t.Run(tt.input, func(t *testing.T) {
			got := longestDistance(tt.input)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
