package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func parseInput() [][]bool {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanLines)

	grid := [][]bool{}
	n := -1

	for scanner.Scan() {
		row := []bool{}
		for c := range strings.SplitSeq(scanner.Text(), "") {
			if c == "#" {
				row = append(row, true)
			} else {
				row = append(row, false)
			}
		}
		if len(row) < 1 {
			panic("empty row")
		}
		if n == -1 {
			n = len(row)
		} else if len(row) != n {
			panic("grid rows are not equal length")
		}
		grid = append(grid, row)
	}
	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	if len(grid) < 1 {
		panic("empty grid")
	}

	return grid
}

func countStraight(m, n int, grid [][]bool, top_left_r, top_left_c int) int {
	cnt := 0
	d := 1
	for {
		if top_left_r+d >= m || top_left_c+d >= n {
			break
		}
		if grid[top_left_r+d][top_left_c] &&
			grid[top_left_r][top_left_c+d] &&
			grid[top_left_r+d][top_left_c+d] {
			cnt++
		}
		d++
	}
	return cnt
}

func countRotated(m, n int, grid [][]bool, top_r, top_c int) int {
	cnt := 0

	for d_y := 1; top_r+d_y < m; d_y++ {
		for d_x := 1; top_c-d_x >= 0; d_x++ {
			left_r, left_c := top_r+d_y, top_c-d_x
			right_r, right_c := top_r+d_x, top_c+d_y
			bottom_r, bottom_c := top_r+d_y+d_x, top_c+d_y-d_x

			if left_r < m && left_c >= 0 &&
				right_r < m && right_c < n &&
				bottom_r < m && bottom_c < n &&
				grid[left_r][left_c] && grid[right_r][right_c] && grid[bottom_r][bottom_c] {
				cnt += 1
			}
		}
	}

	return cnt
}

func main() {
	start := time.Now()
	grid := parseInput()
	m := len(grid)
	n := len(grid[0])

	squaresOnGrid := 0
	squaresRotated := 0

	for r := range m {
		for c := range n {
			if grid[r][c] {
				squaresOnGrid += countStraight(m, n, grid, r, c)
				squaresRotated += countRotated(m, n, grid, r, c)
			}
		}
	}

	fmt.Printf("Part 1: %v\n", squaresOnGrid)
	fmt.Printf("Part 2: %v\n", squaresOnGrid+squaresRotated)
	fmt.Printf("time: %vms\n", time.Since(start).Milliseconds())
}
