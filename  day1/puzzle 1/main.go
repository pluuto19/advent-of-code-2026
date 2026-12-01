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
	for b := 0; b < len(arr); b += 4 { // a 3 digit int is stored byte, byte, byte, so these 3 bytes into string give me the three digit as string
		asByte := []byte{arr[b], arr[b+1], arr[b+2]}
		x, err := strconv.Atoi(string(asByte))
		if err != nil {
			log.Fatalf("could not convert byte to int: %v", err)
		}

		input = append(input, x)
	}

	return input
}
