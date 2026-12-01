package main

import (
	"fmt"
	"slices"

	"github.com/noseglid/advent-of-code/util"
)

type container struct {
	id    int
	count int
}

func main() {
	ids := util.GetFileNumbers("2026/Day1/input")

	c := map[int]container{}

	for _, i := range ids {
		if _, ok := c[i]; !ok {
			c[i] = container{id: i, count: 1}
		} else {
			c[i] = container{id: c[i].id, count: c[i].count + 1}
		}
	}

	all := []container{}
	for _, cc := range c {
		all = append(all, cc)
	}

	slices.SortFunc(all, func(lhs, rhs container) int { return rhs.count - lhs.count })

	fmt.Printf("Most common IDs multiplied (part1): %d\n", all[0].id*all[1].id*all[2].id)

	slices.SortFunc(all, func(lhs, rhs container) int { return lhs.count - rhs.count })
	fmt.Printf("Least common IDs multiplied (part1): %d\n", all[0].id*all[1].id*all[2].id)
}
