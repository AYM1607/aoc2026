package main

import (
	"os"

	"github.com/AYM1607/aoc2026/solutions"
)

func main() {
	if len(os.Args) < 3 {
		panic("arg format: <day> <part>")
	}

	day := os.Args[1]
	part := os.Args[2]
	solutions.Dispatch(day, part)
}
