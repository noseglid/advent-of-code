package main

import (
	"fmt"
	"strings"

	"github.com/noseglid/advent-of-code/util"
)

func instrRepeatsInput(s, instr string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != instr[i%len(instr)] && s[i] != '?' {
			return false
		}
	}
	return true
}

var opts []rune = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func instrOpts(s string) []rune {
	o := map[rune]struct{}{}
	for _, r := range s {
		o[r] = struct{}{}
	}

	sl := []rune{}
	for k := range o {
		sl = append(sl, k)
	}

	return sl
}

func constructTestInstructions(baseInstr string, opts []rune) []string {
	var r []string

	if len(baseInstr) == 1 {
		if baseInstr[0] == '?' {
			for _, o := range opts {
				r = append(r, string([]rune{o}))
			}
			return r
		} else {
			return []string{string([]rune{rune(baseInstr[0])})}
		}
	}

	rest := constructTestInstructions(baseInstr[1:], opts)
	if baseInstr[0] != '?' {
		for _, d := range rest {
			r = append(r, fmt.Sprintf("%c%s", baseInstr[0], d))
		}
	} else {
		for _, o := range opts {
			for _, d := range rest {
				r = append(r, fmt.Sprintf("%c%s", o, d))
			}
		}
	}

	return r
}

func instrmin(s string) int {
	instrOpts := instrOpts(s)

	for i := 1; i <= len(s); i++ {
		baseInstr := s[0:i]
		for _, testInstr := range constructTestInstructions(baseInstr, instrOpts) {
			if instrRepeatsInput(s, testInstr) {
				return len(testInstr)
			}
		}
	}

	panic("no repeating instr matches!")
}

func fits(s string, p int) bool {
	seen := make([]rune, p)
	for i := 0; i < len(s); i++ {
		c := rune(s[i])
		if c == '?' {
			continue
		}
		j := i % p
		if seen[j] == 0 {
			seen[j] = c
		} else if seen[j] != c {
			return false
		}
	}
	return true
}

func instrmin2(s string) int {
	for p := 1; p < len(s); p++ {
		if fits(s, p) {
			return p
		}
	}

	panic("no repeating instr matches!")
}

func main() {
	input := util.GetFileStrings("2026/Day4/input")

	instructions := 0
	for _, s := range input {
		instructions += instrmin(s)
	}

	fmt.Printf("Minimum total instructions (part1): %d\n", instructions)

	full := strings.Join(input, "")

	fmt.Printf("minimum total one barcode (part2): %d\n", instrmin2(full))

}
