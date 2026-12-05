package main

import (
	"fmt"
	"strings"
	_"math"
)

func day3(raw string) {
	raw = strings.TrimRight(raw, "\n")
	lines := strings.Split(raw, "\n")
	grid := make([][]rune, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}
	fmt.Println(grid)

	rowLength := len(grid[0])
	columnLength := len(grid)

	numSquares := 0
	for col := 0; col < columnLength; col++ {
		for row := 0; row < rowLength; row++ {
			if grid[col][row] == '#' {
				//fmt.Printf("Found # at [%d][%d]\n", col, row) // debug
				distance := 0
				for obj := row+1; obj < rowLength; obj++ {
					if grid[col][obj] == '#' {
						distance += 1
						//fmt.Printf("Found 2nd corner at [%d][%d]. Distance: %d\n", col, obj, distance) // debug
						if findSquare(row, col, distance, grid) {
							numSquares += 1
							//fmt.Printf("3rd and 4th corners found. # of squares: %d\n", numSquares) // debug
						} // found square!
					} else { distance += 1 }
				} // current obj
			} // if condition
		} // current row
	} // current column

	fmt.Printf("Num of squares: %d\n", numSquares)
}

func findSquare(row, col, distance int, grid [][]rune) bool {
	if col + distance >= len(grid) { return false }
	if row + distance >= len(grid[0]) { return false }
	if grid[col+distance][row] != '#' { return false }
	if grid[col+distance][row+distance] != '#' { return false }
	return true
}

func distanceFormula(x1, y1, x2, y2 int) int {
	//dx := float64(x2 - x1)
	//dy := float64(y2 - y1)
	//return math.Sqrt(dx*dx + dy*dy)
	return 0
}
