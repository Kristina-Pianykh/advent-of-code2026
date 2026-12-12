package main

import (
	"fmt"
	"slices"
	"strings"

	"aoc2026/pkg"
)

const (
	placeholder = '?'
)

func main() {
	codes := pkg.ReadFileIntoStr("cmd/day4/input.txt")
	bigCode := strings.Join(codes, "")

	fmt.Printf("part 1: %d\n", part1(codes))
	fmt.Printf("part 2: %d\n", part2(bigCode))
}

func part2(code string) int {
	minLen := minimalLen(code)
	return solve(code, minLen)
}

func part1(codes []string) int {
	total := 0
	for _, code := range codes {
		minLen := minimalLen(code)

		if minLen == 0 || minLen == 1 {
			total++
			continue
		}

		instr := solve(code, minLen)
		total += instr

	}

	return total
}

func solve(input string, minLen int) int {
	for l := minLen; l <= len(input); l++ {

		// init map
		offsetPositions := make(map[int][]rune, l)
		for k := range offsetPositions {
			offsetPositions[k] = []rune{}
		}

		for idx, ch := range input {
			pos := idx % l
			offsetPositions[pos] = append(offsetPositions[pos], ch)
		}

		match := true
		for _, v := range offsetPositions {
			cnt := countDistinct(v)
			if cnt > 1 {
				match = false
				break
			}
		}

		if match {
			return l
		}
	}

	return -1
}

// ignoring '?' wildcards
func countDistinct(arr []rune) int {
	distinct := []rune{}

	for _, v := range arr {
		if v == '?' {
			continue
		}

		if !slices.Contains(distinct, v) {
			distinct = append(distinct, v)
		}
	}
	return len(distinct)
}

func minimalLen(code string) int {
	seen := map[string]bool{}

	for _, ch := range code {
		if ch == placeholder {
			continue
		}

		seen[string(ch)] = true
	}

	cnt := 0
	for _, v := range seen {
		if v {
			cnt++
		}
	}
	return cnt
}
