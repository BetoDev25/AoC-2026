package main

import (
	"fmt"
	"strings"
	"strconv"
	"slices"
)

func day8(raw string) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	seed := strings.Split(lines[0], " ")[1]
	passStart, _ := strconv.Atoi(strings.Split(lines[1], " ")[2])
	passLength, _ := strconv.Atoi(strings.Split(lines[2], " ")[2])
	fmt.Println(lines)
	fmt.Println(seed)
	fmt.Println(passStart)
	fmt.Println(passLength)

	day8part1(seed, passStart, passLength)
	day8part2(seed, passStart+100000000000000, passLength)
}

func day8part1(seed string, passStart, passLength int) {
	N := 0
	newSeed := []byte(seed)
	for len(newSeed) < (passStart + passLength) {
		fmt.Printf("%d. Current seed: %s\n", N, newSeed)
		newBit := append([]byte(nil), newSeed[N:2*N+1]...)
		slices.Reverse(newBit)
		newSeed = append(newSeed, newBit...)
		N += 1
	}
	//fmt.Println(string(newSeed))
	fmt.Printf("Password: %s\n", newSeed[passStart-1:passStart+passLength-1])
}

func day8part2(seed string, passStart, passLength int) {
	//find k
	K := 0
	for len(seed)+K*(K+1)/2 < passStart-1+passLength {
		K++
	}

	out := make([]byte, passLength)
	for i := 0; i < passLength; i++ {
		out[i] = charAt([]byte(seed), K, int64(passStart-1+i))
	}
	fmt.Printf("The REAL password: %s\n", out)
}

func charAt(seed []byte, k int, p int64) byte {
	for k > 0 {
		prevLen := int64(len(seed)) + int64(k-1)*int64(k)/2
		if p < prevLen {
			k--
		} else {
			q := p - prevLen
			N := int64(k - 1)
			p = N + (N - q)
			k--
		}
	}
	return seed[p]
}
