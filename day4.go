package main

import (
	"fmt"
	"strings"
)

func day4(raw string) {
	raw = strings.TrimRight(raw, "\n")
	lines := strings.Split(raw, "\n")

	bigLine := strings.ReplaceAll(raw, "\n", "")

	//fmt.Println(bigLine)

	grid := make([][]rune, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}

	sum := 0
	for _, line := range grid {
		sum += findMinPattern(line)
	}

	fmt.Printf("Total sum of patterns: %d\n", sum)

	fmt.Printf("Minimum length of pattern for long barcode: %d\n", findMinPattern([]rune(bigLine)))

}

func findPattern(line []rune) string {
	var pattern []rune
	pattern = append(pattern, line[0])
	for L := 1; L <= len(line); L++ {
		ok := true
		for i := 0; i < len(line); i++ {
			if line[i] != line[i%L] {
				ok = false
				break
			}
		}
		if ok {
			pattern = line[:L]
			break
		}
	} // for loop
	return string(pattern)
}

func findMinPattern(line []rune) int {
	letters, size := getNumLetters(line)
	if size == 0 { return 1 }

	for L := size; L < len(line); L++ {
		slots := make([]rune, L)
		ok := true
		for pos, char := range letters {
			s := pos % L
			if slots[s] == 0 {
				slots[s] = char
			} else if slots[s] != char {
				ok = false
				break
			}
		}
		if ok{
			//fmt.Printf("Min pattern size for line %s: %d\n", string(line), L)
			return L
		}
	}
	//fmt.Printf("Returned size of line %s\n.", string(line))
	return len(line)
}

func getNumLetters(line[]rune) (map[int]rune, int) {
	known := map[int]rune{}
	seen := map[rune]struct{}{}
	for i, char := range line {
		if char == '?' {
			continue
		}
		known[i] = char
		seen[char] = struct{}{}
	}

	return known, len(seen)
}
