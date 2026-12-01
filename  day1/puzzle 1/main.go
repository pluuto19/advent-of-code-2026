package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
)

func main() {
	// read input from input.txt all in one go into a buffer
	fileBuf, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal("could not read the input file")
	}

	input := convertByteArrayToIntArray(fileBuf)

	// ----------- solution ------------
	// convert input array to a map because we need frequencies
	m := make(map[int]int)
	for _, i := range input {
		m[i]++
	}

	// find top 3 by getting the KV pairs of map as a slice and sorting them by freq
	arr := [][]int{}
	for k, v := range m {
		arr = append(arr, []int{k, v})
	}

	slices.SortFunc(arr, func(a, b []int) int {
		return cmp.Compare(b[1], a[1])
	})

	fmt.Println(arr[0][0] * arr[1][0] * arr[2][0])
}

func convertByteArrayToIntArray(arr []byte) []int {
	input := []int{}
	
	// optimise the byte to int conversion by taking each byte and subtracting a fixed offset
	// to convert from ASCII to actual value, then multiplying the first digit by 100 as it's
	// the most significant, middle by 10 and last as is.
	for b := 0; b < len(arr); b += 4 {
		msd := int((arr[b] - 48)) * 100
		midSd := int((arr[b+1] - 48)) * 10
		lsd := int((arr[b+2] - 48))

		input = append(input, msd+midSd+lsd)
	}

	return input
}
