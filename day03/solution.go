package main

import "github.com/MrShanks/advent2026/common"

func main() {
	common.Run("day03", part1, part2)
}

func part1(grid []string) int {
	squares := 0
	for y, row := range grid {
		for x := range len(row) {
			if row[x] != '#' {
				continue
			}
			for size := 1; y+size < len(grid) && x+size < len(row); size++ {
				bottom := grid[y+size]
				if row[x+size] == '#' && bottom[x] == '#' && bottom[x+size] == '#' {
					squares++
				}
			}
		}
	}
	return squares
}

func part2(grid []string) int {
	squares := 0
	for y, row := range grid {
		for x := range len(row) {
			if row[x] != '#' {
				continue
			}
			for dx := 1; y+dx < len(grid) && x+dx < len(row); dx++ {
				maxDY := min(x, len(grid)-1-y-dx)
				for dy := 0; dy <= maxDY; dy++ {
					right := grid[y+dy][x+dx]
					left := grid[y+dx][x-dy]
					opposite := grid[y+dx+dy][x+dx-dy]
					if right == '#' && left == '#' && opposite == '#' {
						squares++
					}
				}
			}
		}
	}
	return squares
}
