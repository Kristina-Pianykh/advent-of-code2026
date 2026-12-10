package main

import (
	"fmt"

	"aoc2026/pkg"

	comb "github.com/mxschmitt/golang-combinations"
)

const (
	placeholder = '?'
)

func main() {
	colors := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	codes := pkg.ReadFileIntoStr("cmd/day4/input.txt")

	instrs := 0
	for _, code := range codes {
		minLen := minimalLen(code)
		fmt.Printf("%s ; min length: %d\n", code, minLen)

		if minLen == 0 || minLen == 1 {
			instrs++
			continue
		}

		combi := comb.Combinations(colors, minLen)
		for _, c := range combi {
			fmt.Printf("%s\n", c)
		}

		break
		// fmt.Printf("%d: ; %s ; minimal length: %d\n", idx, code, minimalLen(code))
	}
}

func instrLen(code string, minLen int, colors []byte) int {
	length := 0
	// roy

	combi := make([]byte, minLen)
	for _, color := range colors {
		combi[0] = byte(color)
	}

	return length
}

func minimalLen(code string) int {
	seen := map[byte]bool{}

	for _, ch := range code {
		if ch == placeholder {
			continue
		}

		seen[byte(ch)] = true
	}

	cnt := 0
	for _, v := range seen {
		if v {
			cnt++
		}
	}
	return cnt
}
