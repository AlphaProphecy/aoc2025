package aoc2025

import (
	"fmt"
	"strconv"
	"strings"
)

func pmod(x int, b int) int {
	return (x%b + b) % b
}

func Part1(input string) {
	var dial int64 = 50

	for i, line := range strings.Split(input, "\n") {
		if len(line) < 2 {
			fmt.Println("Line to short: " + line)
			break
		}

		direction := string(line[0])
		value, err := strconv.ParseInt(line[1:], 10, 0)
		if err != nil {
			fmt.Println("Failed to parse integer on line " + strconv.FormatInt(int64(i), 10) + ": " + line)
		}

		switch direction {
		case "R":
			dial += value
		case "L":
			dial -= value
		default:
			fmt.Println("invalid direction found: " + direction)
			return
		}

		dial = int64(pmod(int(dial), 100))
	}

	fmt.Println(strconv.FormatInt(dial, 10))
}
