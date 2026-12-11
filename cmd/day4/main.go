package main

import (
	"fmt"
	"strings"

	"aoc2026/pkg"
)

const (
	placeholder = '?'
)

var instructions = []int{}

func main() {
	colors := []string{"r", "o", "y", "g", "b", "v"}
	codes := pkg.ReadFileIntoStr("cmd/day4/input.txt")

	for _, code := range codes {
		// if i != 1 {
		// 	continue
		// }
		minLen := minimalLen(code)
		// fmt.Printf("%s ; min length: %d, len(code): %d\n", code, minLen, len(code))

		if minLen == 0 || minLen == 1 {
			instructions = append(instructions, 1)
			continue
		}

		found := false
		for i := minLen; i <= len(code); i++ {
			// if i != 5 {
			// 	continue
			// }
			if genPermutations(colors, i, code) {
				found = true
				break
			}
		}

		if !found {
			fmt.Printf("couldn't find instructions for code: %s\n", code)
		}

		// break
		// if found {
		// 	fmt.Printf("found for code: %s\n", code)
		// } else {
		// 	fmt.Printf("not found for code: %s\n", code)
		// }
		// break
		// fmt.Printf("%d: ; %s ; minimal length: %d\n", idx, code, minimalLen(code))
	}

	fmt.Printf("len(intputs): %d\nlen(instructions): %d\n", len(codes), len(instructions))
	res := 0
	for _, v := range instructions {
		res += v
	}

	fmt.Println(res)
}

func instrLen(code string, minLen int, colors []string) int {
	length := 0
	// roy

	combi := make([]string, minLen)
	for _, color := range colors {
		combi[0] = color
	}

	return length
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

func genPermutations(set []string, k int, code string) bool {
	found := dive(set, k, []string{}, code)
	return found
}

func dive(set []string, k int, currentOutput []string, code string) bool {
	if len(currentOutput) == k {

		reps := len(code)/len(currentOutput) + 1

		// fmt.Printf("\tcurrent: %s\n", strings.Join(currentOutput, ""))
		// fmt.Printf("reps: %d\n", reps)

		s := strings.Repeat(strings.Join(currentOutput, ""), reps)
		// fmt.Printf("s: %s\n", s)
		s = s[:len(code)]
		// fmt.Printf("s: %s\n", s)
		if compare(code, s) {
			fmt.Printf("\tcode: %s, min instr: %s\n", code, strings.Join(currentOutput, ""))
			instructions = append(instructions, k)
			return true
		}
		return false
	}

	for _, v := range set {
		currentOutput = append(currentOutput, v)
		if dive(set, k, currentOutput, code) {
			return true
		}
		// reset
		currentOutput = currentOutput[:len(currentOutput)-1]
	}

	return false
}

func compare(maskedPattern, fullPattern string) bool {
	if len(maskedPattern) != len(fullPattern) {
		return false
	}

	for i, v := range maskedPattern {
		if v == placeholder {
			continue
		}

		if maskedPattern[i] != fullPattern[i] {
			return false
		}
	}

	return true
}
