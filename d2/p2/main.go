package main

import (
	"fmt"
	"log"
	"os"
	"slices"
)

func main() {
	fileBuf, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalf("could not read the input: %v", err)
	}

	input := string(fileBuf)

	dist := [6][6]int{{6, 1, 2, 3, 4, 5},
		{5, 6, 1, 2, 3, 4},
		{4, 5, 6, 1, 2, 3},
		{3, 4, 5, 6, 1, 2},
		{2, 3, 4, 5, 6, 1},
		{1, 2, 3, 4, 5, 6}}

	// for puzzle 2, sort the input in a greedy way

	// convert to runes for individual index handling
	charArr := []rune(input)

	slices.SortFunc(charArr, func(x, y rune) int {
		// return +1 if x > y
		// -1 if x < y
		// 0 if x = y
		wX := customWeights(x, dist)
		wY := customWeights(y, dist)

		if wX > wY {
			return -1
		} else if wX < wY {
			return 1
		} else {
			return 0
		}
	})

	// reassign the same array
	input = string(charArr)

	// now solve the same way as puzzle 1
	fmt.Println(findDistTravelled(input, dist))
}

// customWeights returns a larger number for a waypoint that's furthest from "r"
// we consider with respect to "r" because "r" is our starting waypoint.
func customWeights(x rune, dist [6][6]int) int {
	return dist[convertWaypointsToIndices("r")][convertWaypointsToIndices(string(x))]
}

func findDistTravelled(input string, dist [6][6]int) int {
	tDist := 0
	currWP := "r" // you always start from "r" and the characters of input tell you where to go "next"
	for _, s := range input {
		toStr := string(s)
		// handle negative index heree
		tDist += dist[convertWaypointsToIndices(currWP)][convertWaypointsToIndices(toStr)]
		currWP = toStr // update the current waypoint once you have traversed it
	}

	return tDist
}

func convertWaypointsToIndices(s string) int {
	switch {
	case s == "r":
		return 0
	case s == "o":
		return 1
	case s == "y":
		return 2
	case s == "g":
		return 3
	case s == "b":
		return 4
	case s == "v":
		return 5
	default:
		log.Fatalf("unexpected input character received: the input characters can only be: r, o, y, g, b, v")
		return -1
	}
}
