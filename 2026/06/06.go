package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type inpRow struct {
	num  int
	conn []int
}

func parseStdinInput() []inpRow {
	inpRows := []inpRow{}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		line := scanner.Text()
		numStr, connStr, ok := strings.Cut(line, "-")
		if !ok {
			panic("invalid input row")
		}
		row := inpRow{num: toInt(numStr)}
		for connStr := range strings.SplitSeq(connStr, ",") {
			row.conn = append(row.conn, toInt(connStr))
		}
		inpRows = append(inpRows, row)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return inpRows
}

func toInt(str string) int {
	n, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return int(n)
}

type NodeT uint8

const (
	NodeTCorner NodeT = iota
	NodeTSide
	NodeTInside
)

type node struct {
	t     NodeT
	conns []int
}

type nodeGraph struct {
	graph   map[int]node
	sideLen int
	grid    [][]int
	corners []int
	used    map[int]struct{}
}

func NewNodeGraph(inpRows []inpRow) *nodeGraph {
	graph := map[int]node{}

	connectInner := func(a, b int) {
		if _, ok := graph[a]; !ok {
			graph[a] = node{}
		}
		nodeA := graph[a]
		if !slices.Contains(nodeA.conns, b) {
			nodeA.conns = append(graph[a].conns, b)
			graph[a] = nodeA
		}
	}

	connect := func(a, b int) {
		connectInner(a, b)
		connectInner(b, a)
	}

	for _, row := range inpRows {
		for _, conn := range row.conn {
			connect(row.num, conn)
		}
	}

	corners := []int{}
	sides := []int{}
	insides := []int{}

	setT := func(num int, t NodeT) {
		numNode := graph[num]
		numNode.t = t
		graph[num] = numNode
	}

	for num, numNode := range graph {
		switch len(numNode.conns) {
		case 2:
			corners = append(corners, num)
			setT(num, NodeTCorner)
		case 3:
			sides = append(sides, num)
			setT(num, NodeTSide)
		case 4:
			insides = append(insides, num)
			setT(num, NodeTInside)
		default:
			panic("num with invalid number of connections")
		}
	}

	sideLength := int(math.Sqrt(float64(len(graph))))
	if sideLength*sideLength != len(graph) {
		panic("invalid gridSideLength")
	}
	if sideLength%2 == 0 {
		panic("invalid even sideLength")
	}
	if len(corners) != 4 {
		panic("invalid number of corners-nums")
	}
	if len(sides) != (sideLength-2)*4 {
		panic("invalid number of side-nums")
	}

	return &nodeGraph{
		graph:   graph,
		corners: corners,
		sideLen: sideLength,
		used:    map[int]struct{}{},
	}
}

func (g *nodeGraph) isUsed(num int) bool {
	_, ok := g.used[num]
	return ok
}

func (g *nodeGraph) setUsed(num int) {
	g.used[num] = struct{}{}
}

func (g *nodeGraph) FillGrid() {
	grid := make([][]int, g.sideLen)
	for i := range g.sideLen {
		grid[i] = make([]int, g.sideLen)
	}
	g.grid = grid

	g.used = map[int]struct{}{}

	g.fillPerimeter()
	g.fillInsides()
}

func (g *nodeGraph) fillPerimeter() {
	start := 0
	end := g.sideLen - 1

	// top side
	startCorner := g.corners[0]
	g.grid[start][start] = startCorner
	g.setUsed(startCorner)
	c := start + 1
	for ; c < end; c++ {
		g.grid[start][c] = g.getNext(g.grid[start][c-1], NodeTSide)
	}
	g.grid[start][end] = g.getNext(g.grid[start][end-1], NodeTCorner)

	// right side
	r := start + 1
	for ; r < end; r++ {
		g.grid[r][end] = g.getNext(g.grid[r-1][end], NodeTSide)
	}
	g.grid[end][end] = g.getNext(g.grid[end-1][end], NodeTCorner)

	// bottom side
	c = end - 1
	for ; c > 0; c-- {
		g.grid[end][c] = g.getNext(g.grid[end][c+1], NodeTSide)
	}
	g.grid[end][start] = g.getNext(g.grid[end][start+1], NodeTCorner)

	// left side
	r = end - 1
	for ; r > start; r-- {
		g.grid[r][start] = g.getNext(g.grid[r+1][start], NodeTSide)
	}
	// come back to top-left corner that is already filled
}

func (g *nodeGraph) getNext(num int, t NodeT) int {
	for _, nxt := range g.graph[num].conns {
		if !g.isUsed(nxt) && g.graph[nxt].t == t {
			g.setUsed(nxt)
			return nxt
		}
	}
	panic(fmt.Sprintf("no nxt of type %v", t))
}

func (g *nodeGraph) fillInsides() {
	for i := 1; i <= g.sideLen/2; i++ {
		g.fillLayer(i, i, g.sideLen-(i*2))
	}
}

func (g *nodeGraph) fillLayer(startR, startC, layerLen int) {
	endR, endC := startR+layerLen-1, startC+layerLen-1

	if startR == endR && startC == endC {
		g.grid[startR][startC] = g.getNextFromNeighbors(g.grid[startR][startC-1], g.grid[startR-1][startC])
		return
	}

	// top
	c := startC
	for ; c < endC; c++ {
		g.grid[startR][c] = g.getNextFromNeighbors(g.grid[startR][c-1], g.grid[startR-1][c])
	}

	// right
	r := startR
	for ; r < endR; r++ {
		g.grid[r][endC] = g.getNextFromNeighbors(g.grid[r-1][endC], g.grid[r][endC+1])
	}

	// bottom
	c = endC
	for ; c > startC; c-- {
		g.grid[endR][c] = g.getNextFromNeighbors(g.grid[endR][c+1], g.grid[endR+1][c])
	}

	// left
	r = endR
	for ; r > startR; r-- {
		g.grid[r][startC] = g.getNextFromNeighbors(g.grid[r+1][startC], g.grid[r][startC-1])
	}
}

func (g *nodeGraph) getNextFromNeighbors(neib1, neib2 int) int {
	neib1Conns := g.graph[neib1].conns
	neib2Conns := g.graph[neib2].conns
	for _, nxt := range neib1Conns {
		if slices.Contains(neib2Conns, nxt) && !g.isUsed(nxt) {
			g.setUsed(nxt)
			return nxt
		}
	}
	panic(fmt.Sprintf("no next for neibs %v, %v", neib1, neib2))
}

func (g *nodeGraph) GetCenter() int {
	mid := g.sideLen / 2
	return g.grid[mid][mid]
}

type part2 struct {
	constraints []Constr
	target      int
}

type Constr struct {
	val, r, c int
}

// parseContraints takes a string in format "1=3,4+2=12,5" ("{id}={row},{col}") and parses it to []Constr
func parseConstraints(str string) []Constr {
	constraints := []Constr{}
	for part := range strings.SplitSeq(str, "+") {
		id, rest, partOk := strings.Cut(part, "=")
		row, col, restOk := strings.Cut(rest, ",")
		if !partOk || !restOk {
			panic("invalid constraints format")
		}
		constraints = append(constraints, Constr{val: toInt(id), r: toInt(row), c: toInt(col)})
	}
	return constraints
}

func (part2) toRotated(grid [][]int) [][]int {
	n := len(grid)
	out := make([][]int, n)
	for r := range n {
		row := make([]int, n)
		for c := range n {
			row[c] = grid[c][n-1-r]
		}
		out[r] = row
	}
	return out
}

func (part2) toFlipped(grid [][]int) [][]int {
	n := len(grid)
	out := make([][]int, n)
	for r := range n {
		row := make([]int, n)
		for c := range n {
			row[c] = grid[c][r]
		}
		out[r] = row
	}
	return out
}

func (part2) findNumCoords(gr [][]int, num int) (r, c int, found bool) {
	n := len(gr)
	for r := range n {
		for c := range n {
			if gr[r][c] == num {
				return r, c, true
			}
		}
	}
	return 0, 0, false
}

func (p part2) checkConstraints(gr [][]int) (dr, dc int, ok bool) {
	dr, dc, dset := 0, 0, false
	for _, constr := range p.constraints {
		r, c, found := p.findNumCoords(gr, constr.val)
		if !found {
			return 0, 0, false
		}
		if !dset {
			dr = constr.r - r
			dc = constr.c - c
			dset = true
		} else {
			if constr.r-r != dr || constr.c-c != dc {
				return 0, 0, false
			}
		}
	}
	return dr, dc, true
}

func (p part2) tryFind(gr [][]int) (r, c int, found bool) {
	dr, dc, ok := p.checkConstraints(gr)
	if !ok {
		return 0, 0, false
	}
	r, c, found = p.findNumCoords(gr, p.target)
	if !found {
		return 0, 0, false
	}
	return r + dr, c + dc, true
}

func (p part2) solve(gr [][]int) (r, c int) {
	if r, c, ok := p.tryFind(gr); ok {
		return r, c
	}

	gr = p.toRotated(gr)
	if r, c, ok := p.tryFind(gr); ok {
		return r, c
	}

	gr = p.toRotated(gr)
	if r, c, ok := p.tryFind(gr); ok {
		return r, c
	}

	gr = p.toRotated(gr)
	if r, c, ok := p.tryFind(gr); ok {
		return r, c
	}

	gr = p.toFlipped(gr)
	if r, c, ok := p.tryFind(gr); ok {
		return r, c
	}

	gr = p.toRotated(gr)
	if r, c, ok := p.tryFind(gr); ok {
		return r, c
	}

	gr = p.toRotated(gr)
	if r, c, ok := p.tryFind(gr); ok {
		return r, c
	}

	gr = p.toRotated(gr)
	if r, c, ok := p.tryFind(gr); ok {
		return r, c
	}

	panic("target for provided constraints not found")
}

func main() {
	start := time.Now()

	input := parseStdinInput()
	constraintsFlag := ""
	flag.StringVar(&constraintsFlag, "c", "", "list of constraints for part 2, separated by '+': \"-c 1=2,3+15=10,45\"")
	flag.Parse()

	g := NewNodeGraph(input)
	g.FillGrid()
	p1 := g.GetCenter()
	fmt.Printf("Part 1: %v\n", p1)

	r, c := part2{constraints: parseConstraints(constraintsFlag), target: 2026}.solve(g.grid)
	fmt.Printf("Part 2: %v,%v\n", r, c)

	fmt.Printf("time: %dμs\n", time.Since(start).Microseconds())
}
