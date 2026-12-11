package main

import (
	"fmt"
	"strings"
	"strconv"
	"sort"
	"math/big"
)

type Interval struct{ Lo, Hi int64 }
type IntervalSet []Interval

func day11(raw string) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	fmt.Printf("ID at: %d\n", day11part1(lines, 2026))
	fmt.Printf("Total count: %d\n",day11part2(lines, 2026))
}

func day11part2(lines []string, target int64)  *big.Int {
	states := IntervalSet{{target, target}}

	for i := len(lines)-1; i >= 0; i-- {
		inst := strings.Split(lines[i], " ")

		hasCond := len(inst) >= 9
		var op byte
		var n int64
		if hasCond {
			n, _ = strconv.ParseInt(inst[len(inst)-1], 10, 64)
			if inst[len(inst)-2] == "<" {
				op = '<'
			} else {
				op = '>'
			}
		}

		isReflect := inst[3] == "-"
		if isReflect {
			k, _ := strconv.ParseInt(inst[2], 10, 64)
			if hasCond {
				states = invCondReflect(states, k, op, n)
			} else {
				states = invReflect(states, k)
			}
		} else {
			c, _ := strconv.ParseInt(inst[4], 10, 64)
			if hasCond {
				states = invCondShift(states, c, op, n)
			} else {
				states = invShift(states, c)
			}
		}
		//fmt.Printf("line %d (%q): len=%d states=%v\n", i, lines[i], len(states), states) // DEBUG
	}

	count := big.NewInt(0)
	for _, iv := range states {
		length := big.NewInt(iv.Hi - iv.Lo + 1)
		count.Add(count, length)
	}
	return count
}

func (s IntervalSet) Normalize() IntervalSet {
	if len(s) == 0 { return s }

	sort.Slice(s, func(i, j int) bool { return s[i].Lo < s[j].Lo })
	out := s[:1]
	for _, iv := range s[1:] {
		last := &out[len(out)-1]
		if iv.Lo <= last.Hi+1 { // overlap or touch
			if iv.Hi > last.Hi {
				last.Hi = iv.Hi
			}
		} else {
			out = append(out, iv)
		}
	}
	return out
}

func invShift(s IntervalSet, c int64) IntervalSet {
	out := make(IntervalSet, len(s))
	for i, iv := range s {
		out[i] = Interval{iv.Lo - c, iv.Hi - c}
	}
	return out.Normalize()
}

func invReflect(s IntervalSet, k int64) IntervalSet {
	out := make(IntervalSet, len(s))
	for i, iv := range s {
		out[i] = Interval{k - iv.Hi, k - iv.Lo}
	}
	return out.Normalize()
}

func invCondShift(s IntervalSet, c int64, op byte, n int64) IntervalSet {
	var out IntervalSet
	//fmt.Printf("  invCondShift: c=%d op=%c n=%d input=%v\n", c, op, n, s) // DEBUG
	for _, iv := range s {
		if tLo, tHi, ok := keepWhere(iv, op, n+c); ok {
			//fmt.Printf("    taken: v=[%d,%d] -> pre=[%d,%d]\n", tLo, tHi, tLo-c, tHi-c)
			out = append(out, Interval{tLo - c, tHi - c})
		} else {
			//fmt.Printf("    taken: v=[%d,%d] dropped\n", iv.Lo, iv.Hi) // DEBUG
		}

		if sLo, sHi, ok := keepWhere(iv, notOp(op), n); ok {
			//fmt.Printf("    skipped: v=[%d,%d] -> pre=[%d,%d]\n", sLo, sHi, sLo, sHi) // DEBUG
			out = append(out, Interval{sLo, sHi})
		} else {
			//fmt.Printf("    skipped: v=[%d,%d] dropped\n", iv.Lo, iv.Hi) // DEBUG
		}
	}
	return out.Normalize()
}

func invCondReflect(s IntervalSet, k int64, op byte, n int64) IntervalSet {
	var out IntervalSet
	for _, iv := range s {
		if tLo, tHi, ok := keepWhereReflect(iv, k, op, n); ok {
			out = append(out, Interval{k - tHi, k - tLo})
		}

		if sLo, sHi, ok := keepWhere(iv, notOp(op), n); ok {
			out = append(out, Interval{sLo, sHi})
		}
	}
	return out.Normalize()
}

func keepWhere(iv Interval, op byte, n int64) (lo, hi int64, ok bool) {
	switch op {
		case '<':
			hi = min(iv.Hi, n-1)
			if iv.Lo <= hi { return iv.Lo, hi, true }
		case '>':
			lo = max(iv.Lo, n+1)
			if lo <= iv.Hi { return lo, iv.Hi, true }
		case 'G':
			lo = max(iv.Lo, n)
			if lo <= iv.Hi { return lo, iv.Hi, true }
		case 'L':
			hi = min(iv.Hi, n)
			if iv.Lo <= hi { return iv.Lo, hi, true }
	}
	return 0, 0, false
}

func notOp(op byte) byte {
	if op == '<' {
		return 'G'
	}
	return 'L'
}

func keepWhereReflect(iv Interval, k int64, op byte, n int64) (lo, hi int64, ok bool) {
	var flipped byte
	if op == '<' {
		flipped = '>'
	} else {
		flipped = '<'
	}
	return keepWhere(iv, flipped, k-n)
}

func day11part1(lines []string, target int) int {
	acc := target

	for _, line := range lines {
		instruction := strings.Split(line, " ")
		if len(instruction) > 5 {
			n, _ := strconv.Atoi(instruction[len(instruction)-1])
			if instruction[len(instruction)-2] == ">" {
				if acc <= n { continue }
			} else if acc >= n { continue }
		}
		if instruction[3] == "+" {
			n, _ := strconv.Atoi(instruction[4])
			acc += n
		} else {
			n, _ := strconv.Atoi(instruction[2])
			acc = n - acc
		}
	}

	return acc
}

func numDigits(n int) int {
	if n == 0 { return 1 }
	d := 0
	for n > 0 {
		d++
		n /= 10
	}
	return d
}
