package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func main() {
	// read input from input.txt all in one go into a buffer
	fBuf, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal("could not read the input file")
	}

	// convert bytes into an array of ints
	input := []int{}
	for b := 0; b < len(fBuf); b += 4 { // a 3 digit int is stored byte, byte, byte, so these 3 bytes into string give me the three digit as string
		asByte := []byte{fBuf[b], fBuf[b+1], fBuf[b+2]}
		x, err := strconv.Atoi(string(asByte))
		if err != nil {
			log.Fatalf("could not convert byte to int: %v", err)
		}

		input = append(input, x)
	}

	// build a map of num: freq
	m := make(map[int]int)
	for _, i := range input {
		m[i]++
	}

	// find top 3 by getting the KV pairs of map and sorting them by freq
	marr := [][]int{}
	for k, v := range m {
		marr = append(marr, []int{k, v})
	}

	slices.SortFunc(marr, func(a, b []int) int {
		return cmp.Compare(b[1], a[1])
	})

	fmt.Print(marr[0][0] * marr[1][0] * marr[2][0])
}
