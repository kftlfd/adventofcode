package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func parseInput() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanLines)

	line := ""

	for scanner.Scan() {
		line = scanner.Text()
	}
	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	return line
}

var dist = map[string]map[string]int{}
var nxtMaxDist = map[string][]string{}

func init() {
	waypoints := strings.Split("roygbv", "")

	for i_from, from := range waypoints {
		for i_to, to := range waypoints {
			if _, ok := dist[from]; !ok {
				dist[from] = map[string]int{}
			}
			if from == to {
				dist[from][to] = len(waypoints)
			} else {
				d := i_to - i_from
				if d <= 0 {
					d = len(waypoints) + i_to - i_from
				}
				dist[from][to] = d
			}
			nxtMaxDist[from] = append(nxtMaxDist[from], to)
		}
	}

	for k := range nxtMaxDist {
		slices.SortFunc(nxtMaxDist[k], func(a, b string) int {
			if dist[k][a] > dist[k][b] {
				return -1
			}
			if dist[k][a] < dist[k][b] {
				return 1
			}
			return 0
		})
	}
}

func part1(input string) {
	totalDist := 0
	cur := "r"
	for _, nxt := range strings.Split(input, "") {
		totalDist += dist[cur][nxt]
		cur = nxt
	}
	fmt.Printf("Part 1: %v\n", totalDist)
}

func part2(input string) {
	cnt := map[string]int{}
	for c := range strings.SplitSeq(input, "") {
		cnt[c]++
	}

	maxDist := 0
	cur := "r"

	for {
		stop := true

		for _, nxt := range nxtMaxDist[cur] {
			if cnt[nxt] > 0 {
				maxDist += dist[cur][nxt]
				cnt[nxt]--
				cur = nxt
				stop = false
				break
			}
		}

		if stop {
			break
		}
	}

	fmt.Printf("Part 2: %v\n", maxDist)
}

func main() {
	input := parseInput()
	part1(input)
	part2(input)
}
