package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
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

func calcDistance(currentWaypoint, newWaypoint string) int {
	waypoint := []string{"r", "o", "y", "g", "b", "v"}
	size := len(waypoint)
	start := slices.Index(waypoint, currentWaypoint)
	dist := 0

	for currentWaypoint != newWaypoint || dist == 0 {
		dist++
		currentWaypoint = waypoint[(start+dist)%size]
	}

	return dist
}

func calcFurthestWaypoint(currentWaypoint string, availableWaypoints []string) (string, int) {
	maxDistance := math.MinInt
	var furthestWaypoint string

	for _, waypoint := range availableWaypoints {
		dist := calcDistance(currentWaypoint, waypoint)
		if dist > maxDistance {
			maxDistance = dist
			furthestWaypoint = waypoint
		}
	}

	return furthestWaypoint, maxDistance
}

func solvePartTwo(input []string) int {
	waypointCount := map[string]int{}
	totalDistance := 0
	currentWaypoint := "r"

	for _, waypoint := range input {
		waypointCount[waypoint]++
	}

	for len(waypointCount) != 0 {
		availableWaypoints := make([]string, 0, len(waypointCount))
		for waypoint := range waypointCount {
			availableWaypoints = append(availableWaypoints, waypoint)
		}

		furthestWaypoint, distance := calcFurthestWaypoint(currentWaypoint, availableWaypoints)
		totalDistance += distance
		currentWaypoint = furthestWaypoint
		waypointCount[furthestWaypoint]--
		if waypointCount[furthestWaypoint] == 0 {
			delete(waypointCount, furthestWaypoint)
		}
	}

	return totalDistance
}

func main() {
	input, err := readfile("./day2/input.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println(solvePartTwo(input))
}
