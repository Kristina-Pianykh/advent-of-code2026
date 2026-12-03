package main

import (
	"fmt"
	"slices"

	"aoc2026/pkg"
)

type Num struct {
	v    int64
	idx  int
	freq int
}

type Nums []Num

func main() {
	values := pkg.ReadFileIntoInt("cmd/day1/input.txt")

	nums := make(map[int64]*Num, len(values))
	for i, v := range values {

		if _, ok := nums[v]; !ok {
			nums[v] = &Num{v: v, idx: i}
		}

		nums[v].freq++
		// fmt.Printf("key: %d, freq: %d\n", v, nums[v].freq)
	}

	numsSlice := []*Num{}
	for _, v := range nums {
		numsSlice = append(numsSlice, v)
	}

	slices.SortFunc(numsSlice, func(a, b *Num) int {
		if a.freq > b.freq {
			return -1
		} else if a.freq == b.freq {
			return 0
		} else {
			return 1
		}
	})

	for _, v := range numsSlice {
		fmt.Printf("v: %d, freq: %d\n", v.v, v.freq)
	}

	var res int64 = 1
	for i := 0; i < 3; i++ {
		res = res * numsSlice[i].v
	}

	fmt.Printf("most frequent result: %d\n", res)

	res = 1
	for i := len(numsSlice) - 1; i > len(numsSlice)-4; i-- {
		res = res * numsSlice[i].v
	}

	fmt.Printf("least frequent result: %d\n", res)
}

// func readFile(file_path string) []int64 {
// 	file, err := os.Open(file_path)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
//
// 	lines := []int64{}
// 	scanner := bufio.NewScanner(file)
//
// 	for scanner.Scan() {
// 		line := scanner.Text()
// 		if n, err := strconv.Atoi(line); err != nil {
// 			log.Fatalf("%s not a number\n", line)
// 		} else {
// 			lines = append(lines, int64(n))
// 		}
//
// 		// fmt.Printf("line: %d | Contents: %q \n", line_idx, line)
// 	}
//
// 	err = scanner.Err()
// 	if err != nil {
// 		log.Fatalf("scanner encountered an err: %s", err)
// 	}
//
// 	fmt.Printf("how many numbers: %d\n", len(lines))
//
// 	return lines
// }
