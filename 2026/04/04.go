package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func parseInput() [][]byte {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanLines)

	lines := [][]byte{}

	for scanner.Scan() {
		lines = append(lines, []byte(scanner.Text()))
	}
	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	return lines
}

func tryInstrLen(instrLen int, code []byte) (bool, []byte) {
	n := len(code)
	instr := make([]byte, instrLen)

	for i := 0; ; i += instrLen {
		for instrIdx := range instrLen {
			codeIdx := i + instrIdx

			if codeIdx >= n {
				return true, instr
			}

			if code[codeIdx] != '?' {
				if instr[instrIdx] == 0 {
					instr[instrIdx] = code[codeIdx]
				} else if instr[instrIdx] != code[codeIdx] {
					return false, nil
				}
			}
		}
	}
}

func getMinInstructionLengthForBarcode(barcode []byte) int {
	for instrLen := 1; instrLen <= len(barcode); instrLen++ {
		if ok, _ := tryInstrLen(instrLen, barcode); ok {
			return instrLen
		}
	}
	return -1
}

func part1(input [][]byte) int {
	total := 0
	for _, code := range input {
		total += getMinInstructionLengthForBarcode(code)
	}
	return total
}

func part2(input [][]byte) int {
	giant := []byte{}
	for _, line := range input {
		giant = append(giant, line...)
	}
	return getMinInstructionLengthForBarcode(giant)
}

func main() {
	start := time.Now()
	input := parseInput()

	p1 := part1(input)
	fmt.Printf("Part 1: %v\n", p1)

	p2 := part2(input)
	fmt.Printf("Part 2: %v\n", p2)

	fmt.Printf("time: %vms\n", time.Since(start).Milliseconds())
}
