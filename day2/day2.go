package day2

import (
	_ "embed"
	"fmt"
)

//go:embed input.txt
var input string

func Solution1() {
	curr := 'r'
	traveled := 0
	for _, ins := range input[:len(input)-1] {
		traveled += move(byte(curr), byte(ins))
		curr = ins
	}
	fmt.Println(traveled)
}

func Solution2() {
	var counts [6]int
	traveled := 0
	for _, label := range input[:len(input)-1] {
		counts[posFromLabel(byte(label))]++
	}
	traveled += 6 * counts[0]
	var curr byte = 'r'
	for pos := 5; pos > 0; pos-- {
		if counts[pos] == 0 {
			continue
		}
		next := labelFromPos(pos)
		traveled += move(curr, next)
		traveled += 6 * (counts[pos] - 1)
		curr = next
	}
	fmt.Println(traveled)
}

func move(curr, next byte) int {
	cPos := posFromLabel(curr)
	nPos := posFromLabel(next)
	if cPos == nPos {
		return 6
	} else if nPos > cPos {
		return nPos - cPos
	} else {
		return 6 - cPos + nPos
	}
}

// Pattern: roygbv
func posFromLabel(pos byte) int {
	switch pos {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	}
	panic("invalid pos")
}

// Pattern: roygbv
func labelFromPos(pos int) byte {
	switch pos {
	case 0:
		return 'r'
	case 1:
		return 'o'
	case 2:
		return 'y'
	case 3:
		return 'g'
	case 4:
		return 'b'
	case 5:
		return 'v'
	}
	panic("invalid label")
}
