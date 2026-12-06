package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func checkClose(c io.Closer, err *error) {
	if cerr := c.Close(); cerr != nil && *err == nil {
		*err = cerr
	}
}

func readfile(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return []string{}, err
	}

	defer checkClose(file, &err)
	input := make([]string, 0)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {

		v := scanner.Text()
		if err != nil {
			return []string{}, err
		}
		if err := scanner.Err(); err != nil {
			return []string{}, err
		}

		parts := strings.Split(v, "")
		input = append(input, parts...)
	}

	return input, err
}

func solvePartOne(input []string) int {
	waypoint := []string{"r", "o", "y", "g", "b", "v"}
	waypointSize := len(waypoint)
	currentPosition := "r"
	totalDistance := 0

	for _, nextPosition := range input {
		dist := 0

		for currentPosition != nextPosition || dist == 0 {
			dist++
			totalDistance++
			currentPosition = waypoint[totalDistance%waypointSize]
		}
	}

	return totalDistance
}

func main() {
	input, err := readfile("./day2/input.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println(solvePartOne(input))
}
