package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/noseglid/advent-of-code/util"
)

func distance(path string, from, to rune) int {
	if from == to {
		return len(path)
	}
	s := strings.IndexRune(path, from)
	e := strings.IndexRune(path, to)
	if e < s {
		return len(path) - s + e
	}
	return e - s
}

func run(path string, input []rune) int {
	d, p := 0, 'r'
	for _, r := range input {
		dd := distance(path, p, r)
		d += dd
		p = r
	}
	return d
}
func main() {
	path := "roygbv"
	input := []rune(strings.TrimSpace(util.GetFile("2026/Day2/input")))

	d := run(path, input)
	fmt.Printf("Distance robot travels (part1): %d\n", d)

	order := []rune{'r', 'v', 'b', 'g', 'y', 'o'}
	slices.SortFunc(input, func(rhs, lhs rune) int {
		return slices.Index(order, rhs) - slices.Index(order, lhs)
	})
	d2 := run(path, input)
	fmt.Printf("Max distance robot tavels (part2): %d\n", d2)
}
