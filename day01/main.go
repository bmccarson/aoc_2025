package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const (
	START = 50
	MIN   = 0
	MAX   = 99
)

func main() {
	answer, err := part1("day01/p1.txt")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Printf("Part 1: %d", answer)
}

type code struct {
	direction string
	distance  int
}

func part1(file string) (int, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}

	codes := []code{}

	for part := range strings.SplitSeq(string(content), "\n") {
		if len(part) == 0 {
			continue
		}

		dist, _ := strconv.Atoi(string(part[1:]))

		codes = append(codes, code{
			direction: string(part[0]),
			distance:  dist,
		})
	}

	currentPosition := START
	count := 0

	for _, c := range codes {
		switch c.direction {
		case "L":
			currentPosition = (currentPosition - c.distance) % (MAX + 1)
			if currentPosition < 0 {
				currentPosition = (MAX + 1) + currentPosition
			}
		case "R":
			currentPosition = (currentPosition + c.distance) % (MAX + 1)
		default:
			log.Fatal("unknown direction")

		}
		if currentPosition == 0 {
			count += 1
		}
	}

	return count, nil
}
