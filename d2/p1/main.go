package main

import (
	"log"
	"os"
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

	tDist := 0
	currWP := "r"
	for _, s := range input {
		toStr := string(s)
		
		i := convertWaypointsToIndices(currWP)
		if i < 0 {
			log.Fatalf("invalid index returned")
		}

		j := convertWaypointsToIndices(toStr)
		if j < 0 {
			log.Fatalf("invalid index returned")
		}
		
		tDist += dist[i][j]
		currWP = toStr
	}

	log.Println(tDist)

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
