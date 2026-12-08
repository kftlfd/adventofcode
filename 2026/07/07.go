package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type InstrT uint8

const (
	InstrTAt InstrT = iota
	InstrTFrom
	InstrTBetween
)

type InstrLine struct {
	t            InstrT
	id           string
	r, c         int
	neibA, neibB string
}

func parseInstrLine(raw string) InstrLine {
	if id, rest, ok := strings.Cut(raw, " is at "); ok {
		rStr, cStr, ok := strings.Cut(rest, ",")
		if !ok {
			panic("invalid instr line")
		}
		return InstrLine{t: InstrTAt, id: id, r: toInt(rStr), c: toInt(cStr)}
	}

	if id, rest, ok := strings.Cut(raw, " is between "); ok {
		neibA, neibB, ok := strings.Cut(rest, " and ")
		if !ok {
			panic("invalid instr line")
		}
		return InstrLine{t: InstrTBetween, id: id, neibA: neibA, neibB: neibB}
	}

	if id, rest, ok := strings.Cut(raw, " is "); ok {
		drdcStr, neibA, ok1 := strings.Cut(rest, " from ")
		rStr, cStr, ok2 := strings.Cut(drdcStr, ",")
		if !ok1 || !ok2 {
			panic("invalid instr line")
		}
		return InstrLine{t: InstrTFrom, id: id, r: toInt(rStr), c: toInt(cStr), neibA: neibA}
	}

	panic("invalid instr line")
}

func parseStdinInput() []InstrLine {
	lines := []InstrLine{}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		lines = append(lines, parseInstrLine(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return lines
}

func toInt(str string) int {
	n, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return int(n)
}

type Coord struct {
	r, c int
}

func findCoord(lines []InstrLine, targetId string) Coord {
	coords := map[string]Coord{}

	updCoords := func(id string, r, c int) (changed, ok bool) {
		old, found := coords[id]
		if !found {
			coords[id] = Coord{r: r, c: c}
			return true, true
		}
		if old.r != r || old.c != c {
			fmt.Printf("warn: coords mismatch. reset search")
			return false, false
		}
		return false, true
	}

	changes := true
	for changes {
		changes = false
		reset := false

		for _, line := range lines {
			switch line.t {

			case InstrTAt:
				changed, ok := updCoords(line.id, line.r, line.c)
				if changed {
					changes = true
				}
				if !ok {
					reset = true
				}

			case InstrTFrom:
				cur, okCur := coords[line.id]
				neibA, okA := coords[line.neibA]
				if okA {
					changed, ok := updCoords(line.id, neibA.r+line.r, neibA.c+line.c)
					if changed {
						changes = true
					}
					if !ok {
						reset = true
					}
				}
				if okCur {
					changed, ok := updCoords(line.neibA, cur.r-line.r, cur.c-line.c)
					if changed {
						changes = true
					}
					if !ok {
						reset = true
					}
				}

			case InstrTBetween:
				cur, okCur := coords[line.id]
				neibA, okA := coords[line.neibA]
				neibB, okB := coords[line.neibB]
				if okA && okB {
					changed, ok := updCoords(line.id, (neibA.r+neibB.r)/2, (neibA.c+neibB.c)/2)
					if changed {
						changes = true
					}
					if !ok {
						reset = true
					}
				}
				if okCur && okA {
					dr, dc := cur.r-neibA.r, cur.c-neibA.c
					changed, ok := updCoords(line.neibB, cur.r+dr, cur.c+dc)
					if changed {
						changes = true
					}
					if !ok {
						reset = true
					}
				}
				if okCur && okB {
					dr, dc := cur.r-neibB.r, cur.c-neibB.c
					changed, ok := updCoords(line.neibA, cur.r+dr, cur.c+dc)
					if changed {
						changes = true
					}
					if !ok {
						reset = true
					}
				}
			}
		}

		if reset {
			fmt.Println("reset")
			coords = map[string]Coord{}
			continue
		}
		if target, ok := coords[targetId]; ok {
			return target
		}
	}

	unknown := []InstrLine{}
	for _, line := range lines {
		if _, ok := coords[line.id]; !ok {
			unknown = append(unknown, line)
		}
	}
	fmt.Printf("unknown len=%v\n", len(unknown))

	panic(targetId + " coords not found")
}

func main() {
	start := time.Now()
	input := parseStdinInput()

	p1 := findCoord(input, "SHOVEL")
	fmt.Printf("Part 1: %v,%v\n", p1.r, p1.c)

	// p2 := findCoord(input, "X")
	// fmt.Printf("Part 2: %v,%v\n", p2.r, p2.c)

	fmt.Printf("time: %dμs\n", time.Since(start).Microseconds())
}
