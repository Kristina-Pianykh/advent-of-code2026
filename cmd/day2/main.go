package main

import (
	"fmt"

	"aoc2026/pkg"
)

const (
	path   = "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
	colors = 6
)

func main() {
	lines := pkg.ReadFileIntoStr("cmd/day2/input.txt")
	program := lines[0]

	fmt.Printf("Part 1: %d\n", dist(program, path))
	fmt.Printf("Part 2: %d\n", dist(reassembleProgram(program, path), path))
}

func reassembleProgram(program, path string) string {
	tokens := tokenize(program)
	newProgram := ""

	for pos := 0; pos < len(program); pos++ {
		var maxColor byte = 0
		maxDist := 0

		for color, cnt := range tokens {
			if cnt <= 0 {
				continue
			}

			dist := dist(newProgram+string(color), path)
			if dist > maxDist {
				maxDist = dist
				maxColor = color
			}
		}

		newProgram += string(maxColor)
		tokens[maxColor]--
	}

	return newProgram
}

func tokenize(program string) map[byte]int {
	tokens := make(map[byte]int, colors)
	for _, col := range program {
		if _, ok := tokens[byte(col)]; !ok {
			tokens[byte(col)] = 0
		}

		tokens[byte(col)]++
	}

	return tokens
}

func dist(program, path string) int {
	hops := 0
	for _, nextWaypoint := range program {
		for {
			hops++
			if path[hops%len(path)] == byte(nextWaypoint) {
				break
			}
		}
	}
	return hops
}
