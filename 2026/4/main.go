package main

import (
	"fmt"
	"strings"

	"advent-of-code/utils"
)

func main() {
	lines := utils.ReadLines("input")

	total := 0
	for _, code := range lines {
		total += fewest(code)
	}
	fmt.Println("part 1:", total)
	fmt.Println("part 2:", fewest(strings.Join(lines, "")))
}

func fewest(code string) int {
	for p := 1; ; p++ {
		if fits(code, p) {
			return p
		}
	}
}

func fits(code string, p int) bool {
	seen := make([]byte, p)
	for i := range len(code) {
		ch := code[i]
		if ch == '?' {
			continue
		}
		g := i % p
		if seen[g] == 0 {
			seen[g] = ch
		} else if seen[g] != ch {
			return false
		}
	}
	return true
}
