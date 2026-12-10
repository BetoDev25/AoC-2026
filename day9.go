package main

import (
	"fmt"
	"strings"
)

func day9(raw string) {
	block := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	fmt.Println(block)
	//fmt.Println(block[0])
}
/*
func day9part1(lines []string) {
	traces := map[][]rune{}

	for row, line := range lines {
		for col, trace := range line {
			if trace == "." {
				x := createTrace(trace, lines, row, col)
				if x != 'x' {
					coords := fmt.Sprintf("%d,%d", col, row)
					traces[coords] = x
				}
			} else if trace == '#' {
				continue
			} else {
				coords := fmt.Sprintf("%d,%d", col, row)
				traces[coords] = trace
			}
		}
	}
}

func isValid(grid []string, row, col int) {
	switch grid[row][col]{
		case '.':
			return nil
		case '#':
			return nil
		default:
			return grid[row][col]
	}
}

func createTrace(spot rune, grid []string, y, x int) {
	openings := 0
	top := false
	right := false
	bottom := false
	left := false

	var trace rune

	//check top
	if y > 0 {
		z := isValid(spot, grid, y+1, x)
		if z != nil {
			if z == 'F' || z == '7' || z == '|' || z == '.' {
				top = true
				openings += 1
			}
		}
	}

	//check right
	if x < len(grid[y]) {
		z := isValid(spot, grid, y, x+1)
		if z != nil {
			if z == '7' || z == '-' || z == 'J' || z == '.' {
				right = true
				openings += 1
			}
		}
	}

	// check bottom
	if y < len(grid) {
		z := isValid(spot, grid, y-1, x)
		if z != nil {
			if z == 'L' || z == '|' || z == 'J' || z == '.' {
				bottom = true
				openings += 1
			}
		}
	}

	// check left
	if x > 0 {
		z := isValid(spot, grid, y, x-1)
		if z != nil {
			if z == 'L' || z == '-' || z == 'F' || z == '.' {
				left = true
				openings += 1
			}
		}
	}

	if openings == 2 {
		if top && right { return 'L' }
		if top && bottom { return '|' }
		if top && left { return 'J' }
		if right && left { return '-' }
		if right && bottom { return 'F' }
		if left && bottom { return '7' }
	}

	return '.'
}
*/
