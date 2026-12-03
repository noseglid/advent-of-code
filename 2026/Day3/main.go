package main

import (
	"fmt"

	"github.com/noseglid/advent-of-code/util"
)

func check(grid [][]rune, ix, iy int) int {
	n := 0
	for x := ix + 1; x < len(grid[iy]) && len(grid) > iy+(x-ix); x++ {
		if grid[iy][x] == '#' {
			dist := x - ix
			if grid[iy+dist][ix] == '#' && grid[iy+dist][ix+dist] == '#' {
				n++
			}
		}
	}
	return n
}

func inrange(grid [][]rune, x, y int) bool {
	return y >= 0 && y < len(grid) && x >= 0 && x < len(grid[y])
}

func check2(grid [][]rune, ix, iy int) int {
	n := 0
	for y := iy; y < len(grid); y++ {
		for x := ix + 1; x < len(grid[y]); x++ {
			if grid[y][x] == '#' {
				distx := x - ix
				disty := y - iy
				p3x, p3y := x-disty, y+distx
				p4x, p4y := p3x-distx, p3y-disty

				if inrange(grid, p3x, p3y) &&
					inrange(grid, p4x, p4y) &&
					grid[p3y][p3x] == '#' &&
					grid[p4y][p4x] == '#' {
					n++
				}
			}
		}
	}
	return n
}

func main() {
	grid := util.GetFileRuneGrid("2026/Day3/input")

	sq := 0
	for y := range grid {
		for x, cell := range grid[y] {
			if cell != '#' || x == len(grid[y])-1 {
				continue
			}
			sq += check(grid, x, y)
		}
	}

	fmt.Printf("Number of squares (part1): %d\n", sq)

	sq2 := 0
	for y := range grid {
		for x, cell := range grid[y] {
			if cell != '#' || x == len(grid[y])-1 {
				continue
			}
			sq2 += check2(grid, x, y)
		}
	}
	fmt.Printf("Number of squares with rotation (part2): %d\n", sq2)

}
