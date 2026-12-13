package day1

import (
	"fmt"
	"strconv"
	"strings"
)

func Part2(input string) {
	var dial int64 = 50

	pointedAt0 := 0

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

		start := dial

		switch direction {
		case "R":
			dial += value
			pointedAt0 += int(dial / dialSize)
		case "L":
			if start == 0 {
				pointedAt0 += int(value / dialSize)
			} else if value >= start {
				pointedAt0 += 1 + int((value-start)/dialSize)
			}
			dial -= value
		default:
			fmt.Println("invalid direction found: " + direction)
			return
		}

		dial = int64(pmod(int(dial), dialSize))
	}

	fmt.Println(strconv.FormatInt(dial, 10))
	fmt.Println("Pointed at 0:", pointedAt0)
}
