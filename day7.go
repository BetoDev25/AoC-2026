package main

import (
	"fmt"
	"strings"
	"strconv"
)

func day7(raw string) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	result := make([][]string, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 { continue }
		result = append(result, fields)
	}

	names := map[string]bool{"X": true, "GQMHC": true, "TBVPGS": true, "KF": true, "HBN": true}
	for _, row := range result {
		if names[row[0]] || names[row[len(row)-1]] || (row[2] == "between" && (names[row[len(row)-3]])) {
			fmt.Printf("subj=%-10s parent=%-10s kind=%s\n", row[0], row[len(row)-1], row[2])
		}
	}

	//fmt.Println(result)

	day7part1(result)
}

func day7part1(lines [][]string) {
	visited := map[string][]int{}

	shovel, _, _ := getLine("SHOVEL", lines)
	//x := getLine("X", lines)

	coords := getNode(shovel, lines, visited)
	//coords2 := getNode(x, lines, visited)

	fmt.Printf("SHOVEL is at {%d, %d}\n", coords[0], coords[1])
	//fmt.Printf("X is at {%d, %d}\n", coords2[0], coords2[1])
}

func getNode(node []string, instructions [][]string, visited map[string][]int) []int {
	//fmt.Printf("Visiting node %s \n", node[0])
	if _, ok := visited[node[0]]; ok { return visited[node[0]] }
	switch node[2] {
		case "at":
			x, y, _ := strings.Cut(node[len(node)-1], ",")
			xi, _ := strconv.Atoi(x)
			yi, _ := strconv.Atoi(y)
			visited[node[0]] = []int{xi, yi}
		case "between":
			A := resolve(node[len(node)-3], instructions, visited)
			B := resolve(node[len(node)-1], instructions, visited)
			visited[node[0]] = []int{(A[0] + B[0]) / 2, (A[1] + B[1]) / 2}
		default:
			x, y, _ := strings.Cut(node[2], ",")
			xi, _ := strconv.Atoi(x)
			yi, _ := strconv.Atoi(y)
			A := resolve(node[len(node)-1], instructions, visited)
			visited[node[0]] = []int{A[0] + xi, A[1] + yi}
	}
	return visited[node[0]]
}

func getParent(name string, row []string, side int, instructions [][]string, visited map[string][]int) []int {
	if _, ok := visited[name]; ok { return visited[name] }

	switch row[2] {
		case "at":
			x, y, _ := strings.Cut(row[len(row)-1], ",")
			xi, _ := strconv.Atoi(x)
			yi, _ := strconv.Atoi(y)
			visited[name] = []int{xi, yi}
		case "between":
			var other string
			if side == 1 {
				other = row[len(row)-3] // name is right, other is left
			} else {
				other = row[len(row)-1] // name is left, other is right
			}
			S := resolve(row[0], instructions, visited)
			O := resolve(other, instructions, visited)
			visited[name] = []int{2*S[0] - O[0], 2*S[1] - O[1]}
		default:
			x, y, _ := strings.Cut(row[2], ",")
			xi, _ := strconv.Atoi(x)
			yi, _ := strconv.Atoi(y)
			S := resolve(row[0], instructions, visited)
			visited[name] = []int{S[0] - xi, S[1] - yi}
	}
	return visited[name]
}

func resolve(name string, instructions [][]string, visited map[string][]int) []int {
	row, isParent, side := getLine(name, instructions)
	if isParent { return getParent(name, row, side, instructions, visited) }
	return getNode(row, instructions, visited)
}

func getLine(letter string, instructions [][]string) ([]string, bool, int) {
	for _, row := range instructions {
		if len(row) > 0 && row[0] == letter { return row, false, -1 }
	}
	for _, row := range instructions {
		if row[2] == "between" {
			if row[len(row)-1] == letter {
				return row, true, 1   // right endpoint
			}
			if row[len(row)-3] == letter {
				return row, true, 0   // left endpoint
			}
		} else if row[len(row)-1] == letter {
			return row, true, -1
		}
	}
	return nil, false, -1
}
