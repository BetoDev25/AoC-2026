package main

import (
	"fmt"
	"strings"
	"math"
)

type Point struct { R, C int }

const infeasible = math.MaxInt32 / 4

func day10(raw string) {
	regions := strings.Split(raw, "\n\n")
	total := 1
	for _, region := range regions {
		grid := strings.Split(strings.TrimSpace(region), "\n")
		if len(grid) == 0 || grid[0] == "" { continue }
		result := day10part1(grid)
		sum := 0
		for _, path := range result {
			sum += len(path)
		}
		total *= sum
	}
	fmt.Printf("Total sum: %d\n", total)
}

func day10part1(grid []string) []string {
	robots, shelters := parseRobotsAndShelters(grid)

	n := len(robots)
	allDist := make([][][]int, n)
	allDir := make([][][]byte, n)
	for i, r := range robots {
		allDist[i], allDir[i] = BFSFrom(grid, r)
	}

	D := make([][]int, n)
	for i := range robots {
		D[i] = make([]int, len(shelters))
		for j, s := range shelters {
			D[i][j] = allDist[i][s.R][s.C]
		}
	}

	assignment := hungarian(D)

	paths := make([]string, n)
	for i, j := range assignment {
		paths[i] = reconstruct(allDir[i], robots[i], shelters[j])
	}

	return paths
}

func parseRobotsAndShelters(grid []string) (robots, shelters []Point) {
	for r, row := range grid {
		for c := 0; c < len(row); c++ {
			switch row[c] {
				case '@':
					robots = append(robots, Point{r, c})
				case 'S':
					shelters = append(shelters, Point{r, c})
			}
		}
	}
	return
}

func reconstruct(dir [][]byte, start, goal Point) string {
	var back []byte
	cur := goal
	for cur != start {
		d := dir[cur.R][cur.C]
		back = append(back, d)

		switch d {
			case 'U': cur.R++
			case 'D': cur.R--
			case 'L': cur.C++
			case 'R': cur.C--
		}
	}
	for l, r := 0, len(back)-1; l < r; l, r = l+1, r-1 {
		back[l], back[r] = back[r], back[l]
	}
	return string(back)
}

func hungarian(D [][]int) []int {
	nRobots := len(D)
	nShelters := 0
	if nRobots > 0 {
		nShelters = len(D[0])
	}
	if nRobots == 0 { return nil }

	n := nRobots
	if nShelters > n { n = nShelters }

	cost := make([][]int, n)
	for i := 0; i < n; i++ {
		cost[i] = make([]int, n)
		for j := 0; j < n; j++ {
			switch {
				case i < nRobots && j < nShelters:
					if D[i][j] < 0 {
						cost[i][j] = infeasible
					} else {
						cost[i][j] = D[i][j]
					}
				default:
					cost[i][j] = 0
			}
		}
	}

	match := hungarianSquare(cost)

	result := make([]int, nRobots)
	for i := 0; i < nRobots; i++ {
		j := match[i]
		if j >= nShelters || D[i][j] < 0 {
			result[i] = -1
		} else {
			result[i] = j
		}
	}
	return result
}

func hungarianSquare(a [][]int) []int {
	n := len(a)

	u := make([]int, n+1)
	v := make([]int, n+1)
	p := make([]int, n+1)
	way := make([]int, n+1)

	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0

		minv := make([]int, n+1)
		used := make([]bool, n+1)
		for j := 0; j <= n; j++ {
			minv[j] = infeasible * 2
		}

		for {
			used[j0] = true
			i0 := p[j0]
			delta := infeasible * 2
			j1 := 0

			for j := 1; j <= n; j++ {
				if used[j] { continue }
				cur := a[i0-1][j-1] - u[i0] - v[j]
				if cur < minv[j] {
					minv[j] = cur
					way[j] = j0
				}
				if minv[j] < delta {
					delta = minv[j]
					j1 = j
				}
			}

			for j := 0; j <= n; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else { minv[j] -= delta }
			}

				j0 = j1
				if p[j0] == 0 {
					break
				}
			}

			for {
				j1 := way[j0]
				p[j0] = p[j1]
				j0 = j1
				if j0 == 0 {
					break
				}
			}
		}

		match := make([]int, n)
		for j := 1; j <= n; j++ {
			if p[j] != 0 {
				match[p[j]-1] = j - 1
			}
		}
		return match
}

func BFSFrom(grid []string, start Point) (dist [][]int, dir [][]byte) {
	rows, cols := len(grid), len(grid[0])
	dist = make([][]int, rows)
	dir = make([][]byte, rows)
	for r := range dist {
		dist[r] = make([]int, cols)
		dir[r] = make([]byte, cols)
		for c := range dist[r] {
			dist[r][c] = -1 // unreachable
		}
	}
	q := []Point{start}
	dist[start.R][start.C] = 0

	moves := []struct{dr, dc int; ch byte}{
		{-1, 0, 'U'}, {1, 0, 'D'}, {0, -1, 'L'}, {0, 1, 'R'},
	}

	for len(q) > 0 {
		p := q[0]; q = q[1:]
		for _, m := range moves {
			nr, nc := p.R+m.dr, p.C+m.dc
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols { continue }
			if grid[nr][nc] == '#' { continue }
			if dist[nr][nc] != -1 { continue }
			dist[nr][nc] = dist[p.R][p.C] + 1
			dir[nr][nc] = m.ch
			q = append(q, Point{nr, nc})
		}
	}
	return
}
