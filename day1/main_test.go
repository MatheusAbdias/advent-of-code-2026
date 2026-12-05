package main

import "testing"

func TestSolvePartOne(t *testing.T) {
	input := []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
	expected := 186276

	solved := solvePartOne(input)

	if solved != expected {
		t.Errorf("Expected %d, but got %d", expected, solved)
	}
}

func TestSolvePartTwo(t *testing.T) {
	input := []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
	expected := 193050
	solved := solvePartTwo(input)

	if solved != expected {
		t.Errorf("Expected %d, but got %d", expected, solved)
	}
}
