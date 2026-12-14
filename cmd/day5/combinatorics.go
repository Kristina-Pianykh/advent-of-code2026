package main

func dive2(set []string, prevVal int, currentOutput []string) {
	newVal := parse(currentOutput)

	_, seen := cache[newVal]
	noChange := prevVal == newVal
	tooBig := newVal >= 10000

	if seen || noChange || tooBig {
		return
	}

	cache[newVal] = struct{}{}

	for _, v := range set {
		currentOutput = append(currentOutput, v)
		dive2(set, newVal, currentOutput)
		currentOutput = currentOutput[:len(currentOutput)-1]
	}
}

func dive1(set []string, k, prevVal int, currentOutput []string, outputs map[int]struct{}) {
	newVal := parse(currentOutput)

	if prevVal == newVal {
		return
	}

	if len(currentOutput) == k {
		newVal := parse(currentOutput)
		outputs[newVal] = struct{}{}
		return
	}

	for _, v := range set {
		currentOutput = append(currentOutput, v)
		dive1(set, k, newVal, currentOutput, outputs)
		currentOutput = currentOutput[:len(currentOutput)-1]
	}
}
