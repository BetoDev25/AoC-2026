package main

import (
	"fmt"
	"strings"
)

var colorValue = map[rune]int{
	'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5,
}

func day2(raw string) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "")
	runes := []rune(strings.Join(lines, ""))
	//fmt.Println(lines)
	//fmt.Println(runes)

	base := "roygbv"

	currPos := 0 // letter r
	distance := 0
	for _, char := range runes {
		diff := (colorValue[char] - currPos + len(base)) % len(base)
		if diff == 0 { diff = len(base) }
		//fmt.Printf("Current char: %v. Distance traveled: %d\n", char, diff)
		currPos = (diff + currPos) % len(base)
		//fmt.Printf("Current position: %d\n", currPos)
		distance += diff
	}
	fmt.Printf("Total distance: %d\n", distance)

	// PART 2

	newBase := []rune("roygbv")
	currPos = 0
	distance = 0
	found := false
	for len(runes) > 0 {
		for i := 6; i >= 0; i-- {
			best := (currPos + i) % len(base)
			bestChar := newBase[best]
			for j, char := range runes {
				if char == bestChar {
					currPos = (i + currPos) % len(base)
					runes = append(runes[:j], runes[j+1:]...)
					distance += i
					found = true
					break
				}
			}
			if found {
				found = false
				break
			}
		}
	}
	fmt.Printf("Ideal distance: %d\n", distance)

}

func getDistance(current int, end rune) int {
	distance := (colorValue[end] - current + 6) % 6
	if distance == 0 { return 6 }
	return distance
}
