package main

import (
	"strings"
	"fmt"
	"slices"
	"maps"
	"cmp"
	"strconv"
)

func day1(raw string) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	//fmt.Println(lines)
	common := map[string]int{}
	for _, num := range lines {
		//fmt.Printf("Checking number %s\n", num)
		if _, ok := common[num]; ok {
			common[num] += 1
			continue
		} else {
			common[num] = 1
		}
	}
	fmt.Printf("common: %v\n", common)

	keys := slices.Collect(maps.Keys(common))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(common[b], common[a]),
			cmp.Compare(a, b),
		)
	})
	top3 := keys[:3]
	bottom3 := keys[len(keys)-3:]
	HighestSum := 1
	LowestSum := 1
	for _, num := range top3 {
		n, _ := strconv.Atoi(num)
		HighestSum *= n
	}

	for _, num := range bottom3 {
		n, _ := strconv.Atoi(num)
		LowestSum *= n
	}

	fmt.Printf("Most common ID total: %d\n", HighestSum)
	fmt.Printf("Least common ID total: %d\n", LowestSum)

}
