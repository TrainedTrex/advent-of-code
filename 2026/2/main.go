package main

import (
	"advent-of-code/utils"

	"fmt"
)

func main() {
	program := utils.ReadString("input")
	fmt.Println("part 1:", trvl("roygbv", program))
	fmt.Println("part 2:", trvl("roygbv", rearrange("roygbv", program)))
}

func dist(layout string, pos int, c byte) int {
	d := 1
	for layout[(pos+d)%len(layout)] != c {
		d++
		if d > len(layout) {
			panic(fmt.Sprintf("color %q not in layout %q", c, layout))
		}
	}
	return d
}

func trvl(layout, program string) int {
	pos, ttl := 0, 0
	for _, c := range []byte(program) {
		d := dist(layout, pos, c)
		ttl += d
		pos = (pos + d) % len(layout)
	}

	return ttl
}

func rearrange(layout, program string) string {
	counts := map[byte]int{}
	for _, c := range []byte(program) {
		counts[c]++
	}

	out := make([]byte, 0, len(program))
	pos := 0

	for range len(program) {
		var best byte
		bestD := 0
		for c, n := range counts {
			if n == 0 {
				continue
			}
			if d := dist(layout, pos, c); d > bestD {
				best, bestD = c, d
			}
		}
		out = append(out, best)
		counts[best]--
		pos = (pos + bestD) % len(layout)
	}

	return string(out)
}
