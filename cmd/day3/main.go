package main

import (
	"fmt"

	"aoc2026/pkg"
)

const (
	tree   = '#'
	ground = '.'
)

func solve(inputPath string) int {
	grid := pkg.ReadFileIntoStr(inputPath)
	cnt := 0

	for lineIdx, line := range grid {
		for idx, ch := range line {
			if byte(ch) == ground {
				continue
			}

			if byte(ch) == tree {
				// fmt.Printf("for tree at (%d, %d):\n", lineIdx, idx)
				for y := lineIdx; y < len(grid); y++ {
					for i := idx + 1; i < len(line); i++ {
						if grid[y][i] == tree {
							sideLen := i - idx
							downOutOfBounds := y+sideLen >= len(grid)
							offset := y - lineIdx
							// fmt.Printf("\t(%d, %d), offset: %d, sidelength: %d\n", y, i, offset, sideLen)
							leftOutOfBounds := idx-offset < 0
							treeDownLeft := !leftOutOfBounds && !downOutOfBounds && byte(grid[lineIdx+sideLen][idx-offset]) == tree
							treeDownRight := !downOutOfBounds && i-offset >= 0 && byte(grid[y+sideLen][i-offset]) == tree

							if treeDownLeft && treeDownRight {
								cnt++
							}

						}
					}
				}
			}
		}
	}

	return cnt
}

func main() {
	files := []string{
		"example1.txt",
		"example2.txt",
		"example3.txt",
		"example4.txt",
		"example5.txt",
		"example6.txt",
		"example7.txt",
		"example8.txt",
		"example9.txt",
		"example10.txt",
		"example11.txt",
		"example12.txt",
		"example13.txt",
		"example14.txt",
		"example15.txt",
		"example16.txt",
		"example17.txt",
		"input.txt",
	}

	for _, f := range files {
		cnt := solve("cmd/day3/" + f)
		fmt.Printf("%s cnt: %d\n", f, cnt)
	}
}
