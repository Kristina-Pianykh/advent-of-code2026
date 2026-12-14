package main

import (
	"fmt"
	"strconv"
	"strings"
)

var cache map[int]struct{} = map[int]struct{}{}

func main() {
	set := []string{"6", "bksp", "*8", "9", "1->9", "0->4", "/3", "*9", "oct"}

	fmt.Printf("part 1: %d\n", solve1(set))
	fmt.Printf("part 2: %d\n", solve2(set))
}

func solve1(set []string) int {
	k := 3

	outputs := map[int]struct{}{}
	for i := 1; i <= k; i++ {
		dive1(set, i, -1, []string{}, outputs)
	}

	total := 0
	for k := range outputs {
		total += k
	}

	return total
}

func solve2(set []string) int {
	dive2(set, -1, []string{"0"})

	total := 0
	for k := range cache {
		total += k
	}

	return total
}

func parse(input []string) int {
	res := "0"
	for _, v := range input {
		if _, err := strconv.Atoi(v); err == nil {
			if len(res) == 1 && strings.Compare(res, "0") == 0 {
				res = v
				continue
			}

			res = res + v
		}

		switch {
		case strings.Compare(v, "bksp") == 0:
			if len(res) > 1 {
				res = res[:len(res)-1]
			} else {
				res = "0"
			}
		case strings.HasPrefix(v, "*"):
			intStr := strings.TrimPrefix(v, "*")
			if intV, err := strconv.Atoi(intStr); err == nil {
				// fmt.Printf("intV: %d, res: %s\n", intV, res)
				res = strconv.Itoa(strToInt(res) * intV)
				// fmt.Printf("new res: %s\n", res)
				// } else {
				// 	fmt.Printf("err: %v\n", err)
			}
		case strings.HasPrefix(v, "/"):
			intStr := strings.TrimLeft(v, "/")
			if intV, err := strconv.Atoi(intStr); err == nil {
				res = strconv.Itoa(int(float64(strToInt(res) / intV)))
			}
		case strings.Contains(v, "->"):
			ints := strings.Split(v, "->")
			res = strings.ReplaceAll(res, ints[0], ints[1])
		case strings.Compare(v, "oct") == 0:
			intV, _ := strconv.Atoi(res)
			res = fmt.Sprintf("%o", intV)

			// fmt.Printf("new res: %s\n", res)
		}
	}

	if len(res) > 1 {
		return strToInt(strings.TrimPrefix(res, "0"))
	}

	return strToInt(res)
}

func strToInt(v string) int {
	vv, _ := strconv.Atoi(v)
	return vv
}
