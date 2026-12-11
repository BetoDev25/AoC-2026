package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// go run . -day x -sample
	day := flag.Int("day", 1, "which day to test")
	sample := flag.Bool("sample", false, "use the sample instead")
	flag.Parse()

	var path string
	if *sample {
		path = fmt.Sprintf("input/day%d_sample.txt", *day)
	} else {
		path = fmt.Sprintf("input/day%d.txt", *day)
	}

	raw, err := ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", path, err)
		os.Exit(1)
	}

	switch *day {
		case 1:
			day1(raw)
		case 2:
			day2(raw)
		case 3:
			day3(raw)
		case 4:
			day4(raw)
		case 5:
			day5(raw)
		case 6:
			day6(raw)
		case 7:
			day7(raw)
		case 8:
			day8(raw)
		case 9:
			day9(raw)
		case 10:
			day10(raw)
		case 11:
			day11(raw)
		default:
			fmt.Fprintf(os.Stderr, "no implementation for day %d\n", *day)
			os.Exit(1)
	}
}
