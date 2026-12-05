package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type BtnType uint8

const (
	BtnTN BtnType = iota
	BtnTMult
	BtnTDiv
	BtnTSubst
	BtnTOct
	BtnTBksp
)

type Btn struct {
	t        BtnType
	v, subst int
}

func parseInput() []Btn {
	btns := []Btn{}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		for btnStr := range strings.FieldsSeq(scanner.Text()) {
			btns = append(btns, parseBtn(btnStr))
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return btns
}

func parseBtn(str string) Btn {
	str = str[1 : len(str)-1]
	if str == "oct" {
		return Btn{t: BtnTOct}
	}
	if str == "bksp" {
		return Btn{t: BtnTBksp}
	}
	if num, ok := strings.CutPrefix(str, "*"); ok {
		return Btn{t: BtnTMult, v: toInt(num)}
	}
	if num, ok := strings.CutPrefix(str, "/"); ok {
		return Btn{t: BtnTDiv, v: toInt(num)}
	}
	if subst, num, ok := strings.Cut(str, "->"); ok {
		return Btn{t: BtnTSubst, subst: toInt(subst), v: toInt(num)}
	}
	return Btn{t: BtnTN, v: toInt(str)}
}

func toInt(str string) int {
	n, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return int(n)
}

func toStr(num int) string {
	return strconv.Itoa(int(num))
}

func applyBtn(val int, btn Btn) int {
	switch btn.t {
	case BtnTN:
		return val*10 + btn.v
	case BtnTMult:
		return val * btn.v
	case BtnTDiv:
		return val / btn.v
	case BtnTSubst:
		return toInt(strings.ReplaceAll(toStr(val), toStr(btn.subst), toStr(btn.v)))
	case BtnTOct:
		return toInt(strconv.FormatInt(int64(val), 8))
	case BtnTBksp:
		return val / 10
	default:
		panic("unrecognized button")
	}
}

func part1(buttons []Btn) int {
	seen := make([]bool, 10_000)
	q := make([]uint16, 0, 10_000)
	nxt_q := make([]uint16, 0, 10_000)

	seen[0] = true
	q = append(q, 0)

	for range 3 {
		for _, val := range q {
			for _, btn := range buttons {
				nxt_val := applyBtn(int(val), btn)
				if nxt_val >= 10_000 || seen[nxt_val] {
					continue
				}
				seen[nxt_val] = true
				nxt_q = append(nxt_q, uint16(nxt_val))
			}
		}
		q, nxt_q = nxt_q, q
		nxt_q = nxt_q[:0]
	}

	uniqueSum := 0
	for k, ok := range seen {
		if ok {
			uniqueSum += k
		}
	}
	return uniqueSum
}

func part2(buttons []Btn) int {
	seen := make([]bool, 10_000)
	q := make([]uint16, 0, 10_000)
	nxt_q := make([]uint16, 0, 10_000)

	seen[0] = true
	q = append(q, 0)

	for len(q) > 0 {
		for _, val := range q {
			for _, btn := range buttons {
				nxt_val := applyBtn(int(val), btn)
				if nxt_val >= 10_000 || seen[nxt_val] {
					continue
				}
				seen[nxt_val] = true
				nxt_q = append(nxt_q, uint16(nxt_val))
			}
		}
		q, nxt_q = nxt_q, q
		nxt_q = nxt_q[:0]
	}

	uniqueSum := 0
	for k, ok := range seen {
		if ok {
			uniqueSum += k
		}
	}
	return uniqueSum
}

func main() {
	start := time.Now()
	input := parseInput()

	p1 := part1(input)
	fmt.Printf("Part 1: %v\n", p1)

	p2 := part2(input)
	fmt.Printf("Part 2: %v\n", p2)

	fmt.Printf("time: %dμs\n", time.Since(start).Microseconds())
}
