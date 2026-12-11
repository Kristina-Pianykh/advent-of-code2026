package main

func genPermutations(set []string, k int) []string {
	return dive(set, k, []string{})
}

func dive(set []string, k int, currentOutput []string) []string {
	v := parse(currentOutput)

	if len(currentOutput) == k {
		return []string{v}
	}

	outputs := []string{}
	for _, v := range set {
		currentOutput = append(currentOutput, v)
		if parsedV := parse(currentOutput); len(parsedV) > 4 {
			// reset
			currentOutput = currentOutput[:len(currentOutput)-1]
			continue
		}

		outputs = append(outputs, dive(set, k, currentOutput)...)
		// reset
		currentOutput = currentOutput[:len(currentOutput)-1]
	}

	return outputs
}

// var hasher hash.Hash = sha256.New()
//
// func hashV(input []string) int {
// 	v := strings.Join(input, "")
// 	n, err := hasher.Write([]byte(v))
// 	if err != nil {
// 		log.Fatal(err)
// 	}
//
// 	return n
// }
