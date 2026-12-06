package main

import (
	"strings"
	"fmt"
	"strconv"
)

type node struct {
	state []int
	path []string
	depth int
}

func day5(raw string) {
	buttons := strings.Fields(raw)
	fmt.Println("num buttons:", len(buttons))
	fmt.Println(buttons)


	partOne(buttons)
	partTwo(buttons)
}

func partTwo(buttons []string){
	visited := map[int][]string{0: nil}

	queue := []node{{state: []int{0}, path: nil, depth: 0}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, btn := range buttons {
			next := applyLimited(btn, cur.state)
			n := digitsToInt(next)

			if _, seen := visited[n]; seen { continue }

			newPath := append(append([]string{}, cur.path...), btn)
			visited[n] = newPath
			queue = append(queue, node{state: next, path: newPath, depth: cur.depth + 1})
		}
	}

	sum2 := 0
	for key, _ := range visited {
		sum2 += key
	}

	fmt.Printf("Part 2 sum: %d\n", sum2)
	fmt.Printf("Total visited: %d\n", len(visited))
}

func partOne(buttons []string){
	visited := map[int][]string{0: nil}

	queue := []node{{state: []int{0}, path: nil, depth: 0}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur.depth == 3 { continue }

		for _, btn := range buttons {
			next := applyButton(btn, cur.state)
			n := digitsToInt(next)

			if _, seen := visited[n]; seen { continue }

			newPath := append(append([]string{}, cur.path...), btn)
			visited[n] = newPath
			queue = append(queue, node{state: next, path: newPath, depth: cur.depth + 1})
		}
	}

	sum := 0
	for key, _ := range visited {
		sum += key
	}

	fmt.Printf("Part 1 sum: %d\n", sum)
}


func replace(target, result int, base []int) []int {
	var final []int
	for _, num := range base {
		if num == target {
			final = append(final, result)
		} else {
			final = append(final, num)
		}
	}
	return final
}

func digitsToInt(digits []int) int {
	n := 0
	for _, d := range digits {
		n = n*10 + d
	}
	return n
}

func intToDigits(n int) []int {
	var d []int
	for _, c := range strconv.Itoa(n) { d = append(d, int(c-'0')) }
	return d
}

func applyButton(button string, number []int) []int {
	switch {
		case strings.Contains(button, "->"):
			target, _ := strconv.Atoi(string(button[1]))
			result, _ := strconv.Atoi(string(button[len(button)-2]))
			return replace(target, result, number)
		case strings.Contains(button, "*"):
			num, _ := strconv.Atoi(string(button[2]))
			return intToDigits(num * digitsToInt(number))
		case strings.Contains(button, "/"):
			num, _ := strconv.Atoi(string(button[2]))
			return intToDigits(digitsToInt(number) / num)
		case button == "[oct]":
			v, _ := strconv.ParseInt(strconv.FormatInt(int64(digitsToInt(number)), 8), 10, 64)
			return intToDigits(int(v))
		case button == "[bksp]":
			if len(number) <= 1 { return []int{0} }
			return number[:len(number)-1]
		default:
			num, _ := strconv.Atoi(string(button[1]))
			if len(number) == 1 && number[0] == 0 { return []int{num} }
			return append(number, num)
	}
}

func applyLimited(button string, number []int) []int {
	next := applyButton(button, number)
	if len(next) > 4 { return intToDigits(999999) }
	return next
}
