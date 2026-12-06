package main

import "testing"

func TestSolvePartOne(t *testing.T) {
	testCases := []struct {
		input    []string
		expected int
	}{
		{input: []string{"r", "o", "y", "g", "v"}, expected: 11},
		{input: []string{"v", "b", "g", "y", "o", "r"}, expected: 30},
		{input: []string{"v", "v", "v", "v", "v", "v"}, expected: 35},
	}

	for _, tc := range testCases {
		t.Run(tc.input[0], func(t *testing.T) {
			s := solvePartOne(tc.input)

			if s != tc.expected {
				t.Errorf("Expected %d, but got %d", tc.expected, s)
			}
		})
	}
}

func TestSolvePartTwo(t *testing.T) {
	testCases := []struct {
		input    []string
		expected int
	}{
		{input: []string{"v", "r", "v", "b", "v", "g"}, expected: 33},
		{input: []string{"g", "r", "o", "o", "v", "y", "y", "o", "y", "o"}, expected: 55},
	}

	for _, tc := range testCases {
		t.Run(tc.input[0], func(t *testing.T) {
			s := solvePartTwo(tc.input)

			if s != tc.expected {
				t.Errorf("Expected %d, but got %d", tc.expected, s)
			}
		})
	}
}
