package main

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	"aoc2026/pkg"
)

const shovel = "SHOVEL"

func main() {
	lines := pkg.ReadFileIntoStr("cmd/day7/input.txt")
	m := parse(lines)

	locations := map[string]*point{}
	at := locate(shovel, m, locations)
	fmt.Printf("shovel at %d,%d\n", at.x, at.y)

	atX := locate("PGDNWP", m, locations)
	fmt.Printf("X at %d,%d\n", atX.x, atX.y)
}

func locate(p string, m map[string][]string, locations map[string]*point) *point {
	markers := m[p]
	// if markers == nil || len(markers) == 0 {
	// 	log.Fatalf("expected %s to be present in input.txt\n", p)
	// }

	if v, ok := locations[p]; ok {
		return v
	}

	fmt.Printf("%s\n", p)

	var found *point
	for _, marker := range markers {
		fmt.Printf("\t%s\n", marker)
		switch {
		case strings.Contains(marker, "between"):
			parts := strings.Split(marker, " ")
			location1 := locate(parts[1], m, locations)
			location2 := locate(parts[3], m, locations)
			maxX := int(math.Max(float64(location1.x), float64(location2.x)))
			minX := int(math.Min(float64(location1.x), float64(location2.x)))
			midX := int(math.Abs(float64(location1.x-location2.x)) / 2)
			maxY := int(math.Max(float64(location1.y), float64(location2.y)))
			minY := int(math.Min(float64(location1.y), float64(location2.y)))
			midY := int(math.Abs(float64(location1.y-location2.y)) / 2)
			fmt.Printf("\tmin x: %d, max x: %d, min y: %d, max y: %d\n", minX, maxX, minY, maxY)
			found = &point{x: minX + midX, y: minY + midY}
		case strings.Contains(marker, "from"):
			offsetX, offsetY := extractCoords(marker)
			parts := strings.Split(marker, " ")
			p1 := parts[2]
			location := locate(p1, m, locations)
			found = &point{x: location.x + offsetX, y: location.y + offsetY}
		case strings.Contains(marker, "at"):
			x, y := extractCoords(marker)
			found = &point{x: x, y: y}
		}
		if found != nil {
			break
		}
	}

	locations[p] = found
	fmt.Printf("%s at %d,%d\n======\n", p, found.x, found.y)
	return found
}

func extractCoords(line string) (int, int) {
	var x, y int

	parts := strings.Split(line, " ")
	for _, part := range parts {
		if strings.Contains(part, ",") {
			coords := strings.Split(part, ",")
			if len(coords) != 2 {
				log.Fatalf("%s: coordinates %v must be length 2\n", line, coords)
			}
			x, y = toInt(coords[0]), toInt(coords[1])
			break
		}
	}

	return x, y
}

func toInt(v string) int {
	i, _ := strconv.Atoi(v)
	return i
}

type point struct {
	x, y int
}

func parse(lines []string) map[string][]string {
	m := map[string][]string{}

	for _, line := range lines {
		parts := strings.Split(line, " ")
		if _, ok := m[parts[0]]; !ok {
			m[parts[0]] = []string{}
		}

		m[parts[0]] = append(m[parts[0]], strings.Join(parts[2:], " "))
	}

	return m
}
