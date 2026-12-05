package solutions

import (
	"bufio"
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed input1.txt
var input string

func init() {
	Register("1", DaySols{
		Part1: d1p1,
		Part2: d1p2,
	})
}

type idcount struct {
	id    int
	count int16
}

func parseIDs(initial int16) [1000]int16 {
	var ids [1000]int16
	s := bufio.NewScanner(strings.NewReader(input))
	for s.Scan() {
		p, err := strconv.ParseInt(s.Text(), 10, 16)
		if err != nil {
			panic(fmt.Errorf("parsing id: %w", err))
		}
		ids[p]++
	}
	if initial != 0 {
		for idx := range ids {
			if ids[idx] == 0 {
				ids[idx] = math.MaxInt16
			}
		}
	}
	return ids
}

func d1p1() {
	ids := parseIDs(0)
	var top3 [3]idcount
	// Find top3
	for id, count := range ids {
		if count > top3[0].count {
			top3[2] = top3[1]
			top3[1] = top3[0]
			top3[0] = idcount{
				id:    id,
				count: count,
			}
		} else if count > top3[1].count {
			top3[2] = top3[1]
			top3[1] = idcount{
				id:    id,
				count: count,
			}
		} else if count > top3[2].count {
			top3[2] = idcount{
				id:    id,
				count: count,
			}
		}
	}
	var res int = top3[0].id * top3[1].id * top3[2].id
	fmt.Println(res)
}

func d1p2() {
	ids := parseIDs(math.MaxInt16)
	// Find top3
	var top3 [3]idcount
	top3[0].count = math.MaxInt16
	top3[1].count = math.MaxInt16
	top3[2].count = math.MaxInt16
	for id, count := range ids {
		if count < top3[0].count {
			top3[2] = top3[1]
			top3[1] = top3[0]
			top3[0] = idcount{
				id:    id,
				count: count,
			}
		} else if count < top3[1].count {
			top3[2] = top3[1]
			top3[1] = idcount{
				id:    id,
				count: count,
			}
		} else if count < top3[2].count {
			top3[2] = idcount{
				id:    id,
				count: count,
			}
		}
	}
	var res int = top3[0].id * top3[1].id * top3[2].id
	fmt.Println(res)
}
