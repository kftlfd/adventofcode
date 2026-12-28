package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	T_OBS byte = '#'
	T_DAM byte = '.'
	T_V   byte = '|'
	T_H   byte = '-'
	T_BR  byte = 'F'
	T_BL  byte = '7'
	T_TR  byte = 'L'
	T_TL  byte = 'J'
)

var timeToPrintTrace = map[byte]int{
	T_V:  2,
	T_H:  3,
	T_BR: 5,
	T_BL: 7,
	T_TR: 11,
	T_TL: 13,
}

func parseStdinInput() [][]byte {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanLines)

	grid := [][]byte{}
	for scanner.Scan() {
		grid = append(grid, []byte(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return grid
}

func deduceTraceAt(grid [][]byte, ri, ci int) byte {
	lr, lc := len(grid)-1, len(grid[0])-1

	t, r, b, l := T_OBS, T_OBS, T_OBS, T_OBS
	if ci > 0 {
		l = grid[ri][ci-1]
	}
	if ci < lc {
		r = grid[ri][ci+1]
	}
	if ri > 0 {
		t = grid[ri-1][ci]
	}
	if ri < lr {
		b = grid[ri+1][ci]
	}

	t_open := slices.Contains([]byte{T_V, T_BL, T_BR}, t)
	t_blocked := slices.Contains([]byte{T_OBS, T_H, T_TL, T_TR}, t)

	b_open := slices.Contains([]byte{T_V, T_TL, T_TR}, b)
	b_blocked := slices.Contains([]byte{T_OBS, T_H, T_BL, T_BR}, b)

	l_open := slices.Contains([]byte{T_H, T_TR, T_BR}, l)
	l_blocked := slices.Contains([]byte{T_OBS, T_V, T_TL, T_BL}, l)

	r_open := slices.Contains([]byte{T_H, T_TL, T_BL}, r)
	r_blocked := slices.Contains([]byte{T_OBS, T_V, T_TR, T_BR}, r)

	if t_open && b_open {
		return T_V
	}
	if l_open && r_open {
		return T_H
	}

	if t_open && l_open {
		return T_TL
	}
	if t_open && r_open {
		return T_TR
	}

	if b_open && l_open {
		return T_BL
	}
	if b_open && r_open {
		return T_BR
	}

	if t_blocked {
		if l_blocked {
			return T_BR
		}
		if r_blocked {
			return T_BL
		}
	}
	if b_blocked {
		if l_blocked {
			return T_TR
		}
		if r_blocked {
			return T_TL
		}
	}
	if t_blocked && b_blocked {
		return T_H
	}
	if l_blocked && r_blocked {
		return T_V
	}

	return 0
}

func deduceTraces(grid [][]byte) {
	changes := true
	for changes {
		changes = false

		for r, row := range grid {
			for c, cell := range row {
				if cell != T_DAM {
					continue
				}

				if trace := deduceTraceAt(grid, r, c); trace > 0 {
					grid[r][c] = trace
					changes = true
				}
			}
		}
	}
}

func backtrack(ctx context.Context, grid [][]byte) error {
	m, n := len(grid), len(grid[0])
	lr, lc := m-1, n-1

	const (
		DIR_UP    = 1
		DIR_RIGHT = 2
		DIR_DOWN  = 3
		DIR_LEFT  = 4
		DEADEND   = 5
	)
	DIRS := []int{DIR_UP, DIR_RIGHT, DIR_DOWN, DIR_LEFT}

	PENDING_UP := []byte{T_V, T_BL, T_BR}
	PENDING_RIGHT := []byte{T_H, T_TL, T_BL}
	PENDING_DOWN := []byte{T_V, T_TL, T_TR}
	PENDING_LEFT := []byte{T_H, T_TR, T_BR}

	OPEN_UP := []byte{T_DAM, T_V, T_TL, T_TR}
	OPEN_RIGHT := []byte{T_DAM, T_H, T_TR, T_BR}
	OPEN_DOWN := []byte{T_DAM, T_V, T_BL, T_BR}
	OPEN_LEFT := []byte{T_DAM, T_H, T_TL, T_BL}

	type Step struct {
		r, c        int
		prevDir     int
		nextDirs    []int
		lastDirIdx  int
		wasModified bool
	}

	getPrevStep := func(s Step) (r int, c int, ok bool) {
		switch s.prevDir {
		case DIR_UP:
			return s.r - 1, s.c, true
		case DIR_RIGHT:
			return s.r, s.c + 1, true
		case DIR_DOWN:
			return s.r + 1, s.c, true
		case DIR_LEFT:
			return s.r, s.c - 1, true
		default:
			return 0, 0, false
		}
	}

	getNextStep := func(r, c, nextDir int) Step {
		switch nextDir {
		case DIR_UP:
			return Step{r: r - 1, c: c, prevDir: DIR_DOWN}
		case DIR_RIGHT:
			return Step{r: r, c: c + 1, prevDir: DIR_LEFT}
		case DIR_DOWN:
			return Step{r: r + 1, c: c, prevDir: DIR_UP}
		case DIR_LEFT:
			return Step{r: r, c: c - 1, prevDir: DIR_RIGHT}
		default:
			panic("unknown direction for next step")
		}
	}

	getConnectingTrace := func(prevDir, nextDir int) byte {
		if prevDir == nextDir {
			panic("invalid connection")
		}
		if nextDir < prevDir {
			prevDir, nextDir = nextDir, prevDir
		}
		switch prevDir {
		case DIR_UP:
			switch nextDir {
			case DIR_RIGHT:
				return T_TR
			case DIR_DOWN:
				return T_V
			case DIR_LEFT:
				return T_TL
			}
		case DIR_RIGHT:
			switch nextDir {
			case DIR_DOWN:
				return T_BR
			case DIR_LEFT:
				return T_H
			}
		case DIR_DOWN:
			switch nextDir {
			case DIR_LEFT:
				return T_BL
			}
		}
		panic("connection not found")
	}

	formatDir := func(dir int) string {
		f := map[int]string{
			DIR_UP:    "^",
			DIR_DOWN:  "v",
			DIR_LEFT:  "<",
			DIR_RIGHT: ">",
		}
		if char, ok := f[dir]; ok {
			return char
		}
		return "?"
	}
	formatCanGo := func(canGo []bool) string {
		vals := make([]string, 4)
		for i := range 4 {
			vals[i] = "."
		}
		if canGo[DIR_LEFT-1] {
			vals[0] = formatDir(DIR_LEFT)
		}
		if canGo[DIR_UP-1] {
			vals[1] = formatDir(DIR_UP)
		}
		if canGo[DIR_DOWN-1] {
			vals[2] = formatDir(DIR_DOWN)
		}
		if canGo[DIR_RIGHT-1] {
			vals[3] = formatDir(DIR_RIGHT)
		}
		return strings.Join(vals, "")
	}

	type NxtDirsOut struct {
		nxtDirs []int
		canGo   []bool
		invalid bool
	}

	getNxtDirs := func(grid [][]byte, curR, curC int, prevDir int, isDam bool) (out NxtDirsOut) {
		cell := grid[curR][curC]
		t, r, b, l := T_OBS, T_OBS, T_OBS, T_OBS
		if curR > 0 {
			t = grid[curR-1][curC]
		}
		if curC < lc {
			r = grid[curR][curC+1]
		}
		if curR < lr {
			b = grid[curR+1][curC]
		}
		if curC > 0 {
			l = grid[curR][curC-1]
		}

		canGoDirs := []bool{
			slices.Contains(OPEN_UP, cell),    //up
			slices.Contains(OPEN_RIGHT, cell), // right
			slices.Contains(OPEN_DOWN, cell),  // down
			slices.Contains(OPEN_LEFT, cell),  // left
		}
		pendingDirs := []bool{
			slices.Contains(PENDING_UP, t),    // up
			slices.Contains(PENDING_RIGHT, r), // right
			slices.Contains(PENDING_DOWN, b),  // down
			slices.Contains(PENDING_LEFT, l),  // left
		}
		damDirs := []bool{
			t == T_DAM, // up
			r == T_DAM, // right
			b == T_DAM, // down
			l == T_DAM, // left
		}

		pending := []int{}
		dams := []int{}
		for _, dir := range DIRS {
			if (dir == prevDir) || (!isDam && !canGoDirs[dir-1]) {
				continue
			}
			if pendingDirs[dir-1] {
				pending = append(pending, dir)
				continue
			}
			if damDirs[dir-1] {
				dams = append(dams, dir)
			}
		}

		if prevDir > 0 && len(pending) > 1 {
			out.invalid = true
		} else if len(pending) > 0 {
			out.nxtDirs = append(out.nxtDirs, pending...)
		} else {
			out.nxtDirs = append(out.nxtDirs, dams...)
		}
		out.canGo = append(out.canGo, canGoDirs...)
		if prevDir > 0 {
			out.canGo[prevDir-1] = false
		}
		return out
	}

	isDam := make([][]bool, m)
	for r := range m {
		isDam[r] = make([]bool, n)
	}
	damCnt := 0
	obstacleCnt := 0
	for r, row := range grid {
		for c, cell := range row {
			if cell == T_DAM {
				isDam[r][c] = true
				damCnt++
			}
			if cell == T_OBS {
				obstacleCnt++
			}
		}
	}
	fullPathLen := (m * n) - obstacleCnt

	sortNxtDirs := func(grid [][]byte, curR, curC int, nxtDirs []int) []int {
		sorted := append([]int{}, nxtDirs...)
		slices.SortStableFunc(sorted, func(dirA, dirB int) int {
			stepA := getNextStep(curR, curC, dirA)
			nxtA := getNxtDirs(grid, stepA.r, stepA.c, stepA.prevDir, isDam[stepA.r][stepA.c])

			stepB := getNextStep(curR, curC, dirB)
			nxtB := getNxtDirs(grid, stepB.r, stepB.c, stepB.prevDir, isDam[stepB.r][stepB.c])

			lenA, lenB := len(nxtA.nxtDirs), len(nxtB.nxtDirs)
			return lenA - lenB
		})
		return sorted
	}

	seen := make([][]bool, m)
	for r := range m {
		seen[r] = make([]bool, n)
	}

	q := make([]Step, 0, m*n)
	for c := range n {
		cell := grid[0][c]
		if cell != T_OBS && cell != T_DAM {
			q = append(q, Step{r: 0, c: c})
			seen[0][c] = true
			break
		}
	}
	if len(q) < 1 {
		panic("starting cell not found")
	}

	damLeft := damCnt
	deadendsCnt := 0
	isFinished := false

	for len(q) > 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		cur := &q[len(q)-1]
		cell := grid[cur.r][cur.c]

		if PT2_VERBOSE {
			hl := [][2]int{{cur.r, cur.c}}
			if prevR, prevC, prevOk := getPrevStep(*cur); prevOk {
				hl = append(hl, [2]int{prevR, prevC})
			}
			printBoard(grid,
				fWithRowLimits(cur.r-2, cur.r+2),
				fWithHl(hl...))
			fmt.Printf("%v,%v [%s] -> ", cur.r, cur.c, string(cell))
		}

		if cur.nextDirs == nil {
			nxtD := getNxtDirs(grid, cur.r, cur.c, cur.prevDir, isDam[cur.r][cur.c])
			if PT2_VERBOSE {
				fmt.Printf("(%s) ", formatCanGo(nxtD.canGo))
			}
			cur.nextDirs = sortNxtDirs(grid, cur.r, cur.c, nxtD.nxtDirs)
			cur.lastDirIdx = -1
		}

		curIsDam := isDam[cur.r][cur.c]
		isMovingToNext := false

		for dirIdx, nxtDir := range cur.nextDirs {
			if dirIdx <= cur.lastDirIdx {
				continue
			}
			cur.lastDirIdx = dirIdx
			nxtStep := getNextStep(cur.r, cur.c, nxtDir)

			if curIsDam {
				if !cur.wasModified {
					damLeft--
				}
				grid[cur.r][cur.c] = getConnectingTrace(cur.prevDir, nxtDir)
				cur.wasModified = true
			}

			if seen[nxtStep.r][nxtStep.c] {
				if damLeft == 0 && len(q) == fullPathLen {
					isFinished = true
					break
				}
				continue
			}

			isMovingToNext = true
			seen[nxtStep.r][nxtStep.c] = true
			q = append(q, nxtStep)
			if PT2_VERBOSE {
				if cur.wasModified {
					fmt.Printf("set <%s> -> ", string(grid[cur.r][cur.c]))
				}
				fmt.Printf("moving (%s) %v,%v [%s]\n", formatDir(nxtDir), nxtStep.r, nxtStep.c, string(grid[nxtStep.r][nxtStep.c]))
			}
			break
		}
		if isFinished {
			if PT2_VERBOSE {
				fmt.Printf("finished.\n")
			}
			break
		}
		if !isMovingToNext {
			// pop this step and backtrack to previous
			if cur.wasModified {
				cur.wasModified = false
				damLeft++
				grid[cur.r][cur.c] = T_DAM
			}
			seen[cur.r][cur.c] = false
			q = q[:len(q)-1]
			if PT2_VERBOSE {
				fmt.Printf("deadend, backtracking.\n")
			}
			deadendsCnt++
			if deadendsCnt%1_000_000 == 0 {
				fmt.Printf("deadends: %v\n", deadendsCnt)
			}
		}
	}

	if !isFinished {
		fmt.Printf("deadends: %v\n", deadendsCnt)
		return fmt.Errorf("full path not found")
	}
	return nil
}

func getTotalTimeToPrintMainboard(grid [][]byte) int {
	out := 0
	for r, row := range grid {
		for c, cell := range row {
			if t, ok := timeToPrintTrace[cell]; ok {
				out += t * (1 + r + c*1000)
			}
		}
	}
	return out
}

var boardFormat = map[byte]rune{
	T_OBS: '#',
	T_DAM: '∙',
	T_V:   '│',
	T_H:   '─',
	T_BR:  '┌',
	T_BL:  '┐',
	T_TR:  '└',
	T_TL:  '┘',
}

func formatBoard(grid [][]byte) [][]string {
	out := [][]string{}
	for _, row := range grid {
		rowStr := []string{}
		for _, cell := range row {
			if char, ok := boardFormat[cell]; ok {
				rowStr = append(rowStr, string(char))
			} else {
				rowStr = append(rowStr, string(cell))
			}
		}
		out = append(out, rowStr)
	}
	return out
}

type formatCfg struct {
	minR, maxR int
	hl         [][2]int
}
type FormatOpt func(*formatCfg)

func fWithRowLimits(minR, maxR int) FormatOpt {
	return func(fc *formatCfg) {
		fc.minR = minR
		fc.maxR = maxR
	}
}
func fWithHl(hl ...[2]int) FormatOpt {
	return func(fc *formatCfg) {
		fc.hl = hl
	}
}
func printBoard(grid [][]byte, opts ...FormatOpt) {
	cfg := formatCfg{minR: -1, maxR: -1}
	for _, opt := range opts {
		opt(&cfg)
	}
	board := formatBoard(grid)
	for r, row := range board {
		if (cfg.minR > -1 && r < cfg.minR) || (cfg.maxR > -1 && r > cfg.maxR) {
			continue
		}
		for c, cell := range row {
			if len(cfg.hl) >= 1 && cfg.hl[0][0] == r && cfg.hl[0][1] == c {
				fmt.Printf("\033[37;1m\033[37;4m%s\033[0m", cell)
			} else if len(cfg.hl) >= 2 && cfg.hl[1][0] == r && cfg.hl[1][1] == c {
				fmt.Printf("\033[37;1m%s\033[0m", cell)
			} else {
				fmt.Printf("%s", cell)
			}
		}
		fmt.Printf("\n")
	}
}

var VERBOSE bool
var DO_PT2 bool
var PT2_VERBOSE bool
var PT2_TIMEOUT time.Duration

func main() {
	start := time.Now()

	flag.BoolVar(&VERBOSE, "v", false, "verbose logging")
	flag.BoolVar(&DO_PT2, "p2", false, "do part2 (slow)")
	flag.BoolVar(&PT2_VERBOSE, "p2v", false, "part2 verbose logging")
	flag.DurationVar(&PT2_TIMEOUT, "p2t", 60*time.Second, "part2 timeout")
	flag.Parse()

	grid := parseStdinInput()
	if VERBOSE {
		fmt.Printf("---initial---\n\n")
		printBoard(grid)
		fmt.Printf("\n")
	}

	deduceTraces(grid)
	if VERBOSE {
		fmt.Printf("---deduce---\n\n")
		printBoard(grid)
		fmt.Printf("\n")
	}
	p1 := getTotalTimeToPrintMainboard(grid)
	fmt.Printf("Part 1: %v\n", p1)

	if DO_PT2 {
		ctx, cancel := context.WithTimeout(context.Background(), PT2_TIMEOUT)
		defer cancel()
		err := backtrack(ctx, grid)
		if err != nil {
			fmt.Printf("Part 2 error: %v\n", err.Error())
		} else {
			if VERBOSE {
				fmt.Printf("---backtrack---\n\n")
				printBoard(grid)
				fmt.Printf("\n")
			}
			p2 := getTotalTimeToPrintMainboard(grid)
			fmt.Printf("Part 2: %v\n", p2)
		}
	}

	fmt.Printf("time: %dms\n", time.Since(start).Milliseconds())
}
