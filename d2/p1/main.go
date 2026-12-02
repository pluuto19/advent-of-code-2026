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
	log.Println(input)
}
