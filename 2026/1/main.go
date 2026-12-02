package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"advent-of-code/utils"

	"github.com/TrainedTrex/goku/mathy"
)

func main() {

	c := map[int]int{}
	for _, id := range utils.ReadInts("input") {
		c[id]++
	}

	k := slices.Collect(maps.Keys(c))
	slices.SortFunc(k, func(a, b int) int {
		return cmp.Or(cmp.Compare(c[b], c[a]), cmp.Compare(a, b))
	})

	fmt.Println("Part-1: ", mathy.Multiply(k[:3]))
	fmt.Println("Part-2: ", mathy.Multiply(k[len(k)-3:]))
}
