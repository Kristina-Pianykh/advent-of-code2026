package main

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
)

func main() {
	set := []string{"6", "bksp", "*8", "9", "1->9", "0->4", "/3", "*9", "oct"}
	k := 3

	outputs := [][]string{}
	for i := 1; i <= k; i++ {
		// output := generateCombinations(set, i)
		output := genPermutations(set, i)
		outputs = append(outputs, output...)
	}

	// fmt.Printf("arr: %v\n", output)

	ress := []string{}

	for _, o := range outputs {
		// if i != 2 {
		// 	continue
		// }
		// fmt.Printf("output: %v\n", output[i])
		res := parse(o)
		fmt.Printf("%s: %v\n", res, o)
		// fmt.Printf("result: %q\n", res)
		if !slices.Contains(ress, res) {
			ress = append(ress, res)
		}
	}

	total := 0
	for _, v := range ress {
		intV, err := strconv.Atoi(v)
		if err != nil {
			log.Fatal(err)
		}

		total += intV
	}

	fmt.Printf("totaL: %d\n", total)
}

func parse(input []string) string {
	res := "0"
	for _, v := range input {
		if _, err := strconv.Atoi(v); err == nil {
			if len(res) == 1 && strings.Compare(res, "0") == 0 {
				res = v
				continue
			}

			res = res + v
		}

		// fmt.Printf("res: %s, v: %s\n", res, v)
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
		return strings.TrimPrefix(res, "0")
	}
	return res
}

func strToInt(v string) int {
	vv, _ := strconv.Atoi(v)
	return vv
}
