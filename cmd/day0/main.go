package main

import "fmt"

func main() {
	set := []int{1, 2, 3}
	k := 2
	outputs := genPermutations(set, k)
	for i, v := range outputs {
		fmt.Printf("i: %d, v: %v\n", i, v)
	}
}

func genPermutations(set []int, k int) [][]int {
	return dive(set, k, []int{})
}

func dive(set []int, k int, currentOutput []int) [][]int {
	if len(currentOutput) == k {
		output := make([]int, len(currentOutput))
		copy(output, currentOutput)
		return [][]int{output}
	}

	outputs := [][]int{}
	for _, v := range set {
		currentOutput = append(currentOutput, v)
		outputs = append(outputs, dive(set, k, currentOutput)...)
		currentOutput = currentOutput[:len(currentOutput)-1]
	}

	return outputs
}
