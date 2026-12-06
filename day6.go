package main

import (
	"fmt"
	"strings"
	"strconv"
	"slices"
)

func day6(raw string) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	fmt.Println(lines)

	part1(lines)
}

func part1(lines []string) {
	points := createMap(lines)
	center := 0
	smallest := 99999999
	for key, _ := range points {
		dist := BFS(key, points)
		vals := make([]int, 0, len(dist))
		for _, d := range dist { vals = append(vals, d) }
		ecc := slices.Max(vals)
		if ecc < smallest {
			smallest = ecc
			center = key
		}
		//fmt.Printf("Eccentricity of point %d is %d\n", key, ecc)
	}
	fmt.Printf("Center node is %d with eccentricity of %d.\n", center, smallest)
}

func createMap(lines []string) map[int][]int{
	sym := map[int]map[int]bool{}
	add := func(a, b int) {
		if sym[a] == nil { sym[a] = map[int]bool{} }
		if sym[b] == nil { sym[b] = map[int]bool{} }
		sym[a][b] = true
		sym[b][a] = true
	}

	for _, line := range lines {
		parts := strings.Split(line, ",")
		left := strings.Split(parts[0], "-")
		a, _ := strconv.Atoi(left[0])
		b, _ := strconv.Atoi(left[1])
		add(a, b)

		right := []string{}
		if len(parts) > 1 { right = strings.Fields(strings.ReplaceAll(strings.Join(parts[1:], ","), ",", " ")) }
		for _, s := range right {
			num, _ := strconv.Atoi(s)
			add(a, num)
		}
	}

	result := map[int][]int{}
	for k, set := range sym {
		list := make([]int, 0, len(set))
		for v := range set {
			list = append(list, v)
		}
		result[k] = list
	}

	fmt.Println(result)
	return result
}

func BFS(start int, points map[int][]int) map[int]int {
	visited := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbor := range points[current] {
			if _, ok := visited[neighbor]; !ok {
				visited[neighbor] = visited[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return visited
}
