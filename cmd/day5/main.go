package main

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
)

//	{
//		//level
//		1:
//			// hash the sequnce of button presses to the resolved value
//		  57d51a06.. : "1835"
//		  eab24675.. : "348"
//		...
//	}
var cache map[int]map[int]string

// 34872467
func main() {
	cache = make(map[int]map[int]string, 100)
	// set := []string{"6", "bksp", "*8", "9", "1->9", "0->4", "/3", "*9", "oct"}
	set := []string{"9", "*9", "/2", "1->9", "oct", "bksp"}
	k := 12

	outputs := []string{}
	for i := 1; i <= k; i++ {
		fmt.Printf("i: %d\n", i)
		output := genPermutations(set, i)
		outputs = append(outputs, output...)
	}

	ress := []string{}

	for _, o := range outputs {
		if !slices.Contains(ress, o) {
			// fmt.Printf("%v\n", o)
			ress = append(ress, o)
		}
	}

	fmt.Printf("len(outputs): %d\n", len(ress)) // 120 | 96?

	total := 0
	for _, v := range ress {
		intV, err := strconv.Atoi(v)
		if err != nil {
			log.Fatal(err)
		}

		total += intV
	}

	fmt.Printf("total: %d\n", total)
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
