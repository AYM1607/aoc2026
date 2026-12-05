package solutions

import (
	"bufio"
	_ "embed"
	"fmt"
	"strings"
)

func init() {
	Register("3", DaySols{
		Part1: d3p1,
	})
}

//go:embed input3.txt
var input3 string

func d3ParseInput() [141][141]bool {
	var res [141][141]bool
	ir := strings.NewReader(input3)
	s := bufio.NewScanner(ir)
	row := 0
	for ; s.Scan(); row++ {
		for col, tile := range s.Bytes() {
			res[row][col] = tile == '#'
		}
	}
	return res
}

// This problme stinks of DP. For every tile you only check if there's squares
// that end there
func d3p1() {
	tiles := d3ParseInput()
	var dp [141][141]int
	for r := 1; r < 141; r++ {
		rowacc := 0
		for c := 1; c < 141; c++ {
			rowacc += d3SquaresEndingAt(tiles, r, c)
			dp[r][c] = dp[r-1][c] + rowacc
		}
	}
	fmt.Println(dp[140][140])

}

func d3SquaresEndingAt(tiles [141][141]bool, r, c int) int {
	count := 0
	if !tiles[r][c] {
		return 0
	}
	for delta := 1; delta <= min(r, c); delta++ {
		if tiles[r-delta][c] && tiles[r][c-delta] && tiles[r-delta][c-delta] {
			count++
		}
	}
	return count
}
