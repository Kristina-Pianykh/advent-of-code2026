package pkg

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func ReadFileIntoInt(filePath string) []int64 {
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}

	lines := []int64{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		if n, err := strconv.Atoi(line); err != nil {
			log.Fatalf("%s not a number\n", line)
		} else {
			lines = append(lines, int64(n))
		}
	}

	err = scanner.Err()
	if err != nil {
		log.Fatalf("scanner encountered an err: %s", err)
	}

	return lines
}

func ReadFileIntoStr(filePath string) []string {
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}

	lines := []string{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	err = scanner.Err()
	if err != nil {
		log.Fatalf("scanner encountered an err: %s", err)
	}

	return lines
}
