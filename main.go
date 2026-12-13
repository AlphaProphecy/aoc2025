package main

import (
	"aoc2025/day1"
	"aoc2025/day2"
	"fmt"
	"os"
)

func readWholeFileToString(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func getOperation(program string) (func(string), error) {
	switch program {
	case "day1_p1":
		return day1.Part1, nil
	case "day1_p2":
		return day1.Part2, nil
	case "day2_p1":
		return day2.Part1, nil
	default:
		return nil, fmt.Errorf("unknown program specified")
	}
}

func main() {
	programArgs := os.Args
	programArgsLength := len(programArgs)

	if programArgsLength < 2 {
		fmt.Println("No program specified")
		return
	}

	if programArgsLength < 3 {
		fmt.Println("No input file specified")
		return
	}

	filePath := programArgs[2]

	contents, err := readWholeFileToString(filePath)
	if err != nil {
		fmt.Println("Error opening file: " + filePath)
		return
	}

	program := programArgs[1]
	op, err := getOperation(program)
	if err != nil {
		fmt.Println(err)
		return
	}
	op(contents)
}
