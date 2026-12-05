package main

import (
	"fmt"
	"sort"

	"github.com/MatheusAbdias/advent-of-code-2026/pkg"
)

func mult(values []int) int {
	total := 1

	for _, v := range values {
		total *= v
	}
	return total
}

func counterApears(input []int) map[int]int {
	apears := make(map[int]int)
	for _, value := range input {
		count := 1
		if occ, ok := apears[value]; ok {
			count = occ + 1
		}

		apears[value] = count
	}

	return apears
}

func sortMapByValue(m map[int]int) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return m[keys[i]] < m[keys[j]]
	})

	return keys
}

func solvePartOne(input []int) int {
	apears := counterApears(input)
	keys := sortMapByValue(apears)

	return mult(keys[len(keys)-3:])
}

func solvePartTwo(input []int) int {
	apears := counterApears(input)
	keys := sortMapByValue(apears)

	return mult(keys[:3])
}

func main() {
	input, err := pkg.Readfile("./day1/input.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println(solvePartTwo(input))
}
