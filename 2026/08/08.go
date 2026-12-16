package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Input struct {
	seed           string
	passwordStart  int
	passwordLength int
}

func parseStdinInput() Input {
	inp := Input{}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanLines)

	i := 0
	for scanner.Scan() {
		i++

		switch i {
		case 1:
			seed, ok := strings.CutPrefix(scanner.Text(), "Seed: ")
			if !ok {
				panic("no seed line")
			}
			inp.seed = seed

		case 2:
			passwStartStr, ok := strings.CutPrefix(scanner.Text(), "Password start: ")
			if !ok {
				panic("no password-start line")
			}
			passwdStart, err := strconv.Atoi(passwStartStr)
			if err != nil {
				panic(err)
			}
			inp.passwordStart = passwdStart

		case 3:
			passwLenStr, ok := strings.CutPrefix(scanner.Text(), "Password length: ")
			if !ok {
				panic("no password-length line")
			}
			passwdLen, err := strconv.Atoi(passwLenStr)
			if err != nil {
				panic(err)
			}
			inp.passwordLength = passwdLen
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return inp
}

func findPassw(inp Input) string {
	extended := []byte(inp.seed)
	passwStart := inp.passwordStart - 1
	end := passwStart + inp.passwordLength

	for i := 0; len(extended) < end; i++ {
		step_chars := append([]byte{}, extended[i:i+i+1]...)
		slices.Reverse(step_chars)
		extended = append(extended, step_chars...)
	}

	return string(extended[passwStart:end])
}

type reduction struct {
	seedLen, step, prefix, passwLen, suffix, afterStepLen, reducedPasswStart int
}

func reduce(seedLen int, passwStart int, passwLen int) (reduction, error) {
	passwEnd := passwStart + passwLen - 1
	extendedLen := seedLen
	steps := 0
	for extendedLen < passwEnd {
		steps++
		extendedLen += steps
	}

	lastStep := steps
	lastStart := extendedLen - lastStep
	prefix := passwStart - lastStart
	suffix := extendedLen - passwEnd

	if prefix < 0 {
		return reduction{}, fmt.Errorf("can't reduce")
	}

	return reduction{
		seedLen:           lastStart,
		step:              steps,
		prefix:            prefix,
		passwLen:          passwLen,
		suffix:            suffix,
		afterStepLen:      extendedLen,
		reducedPasswStart: steps + suffix,
	}, nil
}

func part2(inp Input) string {
	seed := inp.seed
	passwLen := inp.passwordLength
	passwStart := inp.passwordStart + 100_000_000_000_000

	reductions := 0
	for {
		r, err := reduce(len(seed), passwStart, passwLen)
		if err != nil {
			break
		}
		reductions++
		passwStart = r.reducedPasswStart
	}

	passw := findPassw(Input{seed: seed, passwordStart: passwStart, passwordLength: passwLen})

	if reductions%2 == 1 {
		flipped := []byte(passw)
		slices.Reverse(flipped)
		passw = string(flipped)
	}

	return passw
}

func main() {
	start := time.Now()
	input := parseStdinInput()

	p1 := findPassw(input)
	fmt.Printf("Part 1: %s\n", p1)

	p2 := part2(input)
	fmt.Printf("Part 2: %s\n", p2)

	fmt.Printf("time: %dms\n", time.Since(start).Milliseconds())
}
