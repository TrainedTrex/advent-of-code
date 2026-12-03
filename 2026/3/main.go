package main

import (
	"fmt"

	"advent-of-code/utils"
)

func main() {
	grid := utils.ReadLines("input")
	fmt.Println("part 1:", countSquares(grid))
	fmt.Println("part 2:", countRotated(grid))
}

func countSquares(grid []string) int {
	count := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != '#' {
				continue
			}
			for k := 1; r+k < len(grid) && c+k < len(grid[r]); k++ {
				if grid[r][c+k] == '#' && grid[r+k][c] == '#' && grid[r+k][c+k] == '#' {
					count++
				}
			}
		}
	}
	return count
}

// Each pair of trees A, B is tried as one side; the side turned 90 Deg gives the
// other two corners. Only sides with dc >= 1 and dr >= 0 are used, so each
// square is counted once.
func countRotated(grid []string) int {
	type point struct{ r, c int }
	trees := map[point]bool{}
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] == '#' {
				trees[point{r, c}] = true
			}
		}
	}

	count := 0
	for a := range trees {
		for b := range trees {
			dr, dc := b.r-a.r, b.c-a.c
			if dc < 1 || dr < 0 {
				continue
			}
			if trees[point{a.r + dc, a.c - dr}] && trees[point{b.r + dc, b.c - dr}] {
				count++
			}
		}
	}
	return count
}
