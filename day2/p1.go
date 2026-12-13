package day2

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func isInvalidId(id int) bool {
	if id < 10 {
		return false
	}

	power := int(math.Log10(float64(id))) - 1

	if power%2 != 0 {
		return false
	}

	factor := int(math.Pow10(power/2 + 1))

	remainder := id % factor

	return id/factor == remainder
}

func Part1(input string) {
	ranges := strings.Split(input, ",")

	invalidIds := 0
	for _, r := range ranges {
		parts := strings.Split(r, "-")
		if len(parts) != 2 {
			fmt.Println("invalid range supplied: " + r)
			return
		}

		start, err1 := strconv.Atoi(parts[0])
		if err1 != nil {
			fmt.Println("invalid start of range: " + parts[0])
			return
		}

		end, err2 := strconv.Atoi(parts[1])
		if err2 != nil {
			fmt.Println("invalid end of range: " + parts[1])
			return
		}

		for i := start; i <= end; i++ {
			if isInvalidId(i) {
				invalidIds += i
			}
		}
	}
	fmt.Println("Sum of invalid IDs: ", invalidIds)
}
