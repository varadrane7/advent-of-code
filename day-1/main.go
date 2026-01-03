package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

var arrow int = 50
var zeroCount1 = 0
var zeroCount2 = 0

func main() {
	fileHandle, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer fileHandle.Close()

	scanner := bufio.NewScanner(fileHandle)
	for scanner.Scan() {
		line := scanner.Text()
		// Find of the dial moves left or right
		if strings.Contains(line, "L") {
			offset, _ := strconv.Atoi(strings.TrimLeft(line, "L"))
			rotateLeft(offset)
		} else {
			offset, _ := strconv.Atoi(strings.TrimLeft(line, "R"))
			rotateRight(offset)
		}
		if arrow == 0 {
			zeroCount1++
		}
	}
	fmt.Printf("The dial pointed to 0 a total of %d times\n", zeroCount1)
	fmt.Printf("The dial went through 0 a total of %d times\n", zeroCount2)
}

func rotateLeft(offset int) {
	for offset > 0 {
		offset--
		arrow--
		if arrow == -1 {
			arrow = 99
		}
		if arrow == 0 {
			zeroCount2++
		}
	}
}

func rotateRight(offset int) {
	for offset > 0 {
		offset--
		arrow++
		if arrow == 100 {
			arrow = 0
			zeroCount2++
		}
	}
}
