package main

func generateCombinations(set []string, dimension int) [][]string {
	output := [][]string{}
	currentOutput := []string{}
	addNextItem(set, dimension, currentOutput, &output)
	// fmt.Printf("output in gen combis: %v\n", output)
	return output
}

func addNextItem(set []string, dimension int, currentOutput []string, output *[][]string) {
	if dimension == 0 {
		newOutput := make([]string, len(currentOutput))
		copy(newOutput, currentOutput)
		*output = append(*output, newOutput)
		// fmt.Printf("output: %v\n", output)
	} else {
		for i := range len(set) {
			currentOutput = append(currentOutput, set[i])
			addNextItem(set, dimension-1, currentOutput, output)
			currentOutput = currentOutput[:len(currentOutput)-1]
		}
	}
}

// mine
func genPermutations(set []string, k int) [][]string {
	return dive(set, k, []string{})
}

func dive(set []string, k int, currentOutput []string) [][]string {
	if len(currentOutput) == k {
		output := make([]string, len(currentOutput))
		copy(output, currentOutput)
		return [][]string{output}
	}

	outputs := [][]string{}
	for _, v := range set {
		currentOutput = append(currentOutput, v)
		outputs = append(outputs, dive(set, k, currentOutput)...)
		currentOutput = currentOutput[:len(currentOutput)-1]
	}

	return outputs
}
