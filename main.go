package main

import (
	"os"

	"github.com/AYM1607/aoc2026/day1"
	"github.com/AYM1607/aoc2026/day2"
)

func main() {
	if len(os.Args) < 3 {
		panic("arg format: <day> <part>")
	}

	day := os.Args[1]
	part := os.Args[2]
	switch day {
	case "1":
		switch part {
		case "1":
			day1.Solution1()
		case "2":
			day1.Solution2()
		}
	case "2":
		switch part {
		case "1":
			day2.Solution1()
		case "2":
			day2.Solution2()
		}
	}
}
