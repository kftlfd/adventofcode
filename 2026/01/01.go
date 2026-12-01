package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func parseInput() []int {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanLines)

	inp := []int{}

	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		inp = append(inp, num)
	}
	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	return inp
}

func main() {
	input := parseInput()

	// Part 1

	cnt := map[int]int{}

	for _, num := range input {
		cnt[num]++
	}

	items := [][2]int{}
	for k, v := range cnt {
		items = append(items, [2]int{k, v})
	}

	if len(items) < 3 {
		panic("len(items) < 3")
	}

	// sort in desc order (larger first)
	slices.SortFunc(items, func(a, b [2]int) int {
		if a[1] == b[1] {
			return 0
		}
		if a[1] > b[1] {
			return -1
		}
		return 1
	})

	threeMostCommonProduct := items[0][0] * items[1][0] * items[2][0]
	fmt.Printf("Part 1: %v\n", threeMostCommonProduct)

	// Part 2

	n := len(items)
	threeLeastCommonProduct := items[n-1][0] * items[n-2][0] * items[n-3][0]
	fmt.Printf("Part 2: %v\n", threeLeastCommonProduct)
}
