package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/noseglid/advent-of-code/util"
)

type op int

const (
	opNumber op = iota
	oMultiply
	opDivide
	opReplace
	opOct
	opBksp
)

type Button interface {
	Op(int) int
}

type buttonNumber struct {
	number int
}

func (b buttonNumber) Op(i int) int {
	if i == 0 {
		return b.number
	}
	return util.MustAtoi(fmt.Sprintf("%d%d", i, b.number))
}

type buttonMultiply struct {
	number int
}

func (b buttonMultiply) Op(i int) int {
	return i * b.number
}

type buttonDivide struct {
	number int
}

func (b buttonDivide) Op(i int) int {
	return i / b.number
}

type buttonReplace struct {
	from, to int
}

func (b buttonReplace) Op(i int) int {
	return util.MustAtoi(strings.ReplaceAll(strconv.Itoa(i), strconv.Itoa(b.from), strconv.Itoa(b.to)))
}

type buttonOct struct {
}

func (b buttonOct) Op(i int) int {
	return util.MustAtoi(strconv.FormatInt(int64(i), 8))
}

type buttonBksp struct {
}

func (b buttonBksp) Op(i int) int {
	return i / 10
}

func pressButtons(buttons []Button, seen map[int]bool, nleft int, number int) {
	if nleft == 0 {
		return
	}

	for _, b := range buttons {
		n := b.Op(number)
		seen[n] = true
		pressButtons(buttons, seen, nleft-1, n)
	}
}

func pressButtons2(buttons []Button, seen map[int]bool, number int) {
	for _, b := range buttons {
		n := b.Op(number)
		if n >= 10000 {
			continue
		}

		if _, ok := seen[n]; ok {
			continue
		}

		seen[n] = true
		pressButtons2(buttons, seen, n)
	}
}

func main() {
	// input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	input := "[1->9] [oct] [*9] [3] [0->9] [bksp] [/2] [*8] [7]"

	buttons := []Button{}

	for def := range strings.SplitSeq(input, " ") {
		in := def[1 : len(def)-1]
		if strings.Contains(in, "*") {
			buttons = append(buttons, buttonMultiply{number: int(in[1] - '0')})
		} else if strings.Contains(in, "/") {
			buttons = append(buttons, buttonDivide{number: int(in[1] - '0')})
		} else if strings.Contains(in, "->") {
			buttons = append(buttons, buttonReplace{from: int(in[0] - '0'), to: int(in[3] - '0')})
		} else if strings.Contains(in, "oct") {
			buttons = append(buttons, buttonOct{})
		} else if strings.Contains(in, "bksp") {
			buttons = append(buttons, buttonBksp{})
		} else {
			buttons = append(buttons, buttonNumber{number: int(in[0] - '0')})
		}
	}

	seen := map[int]bool{}
	pressButtons(buttons, seen, 3, 0)
	s := 0
	for k := range seen {
		s += k
	}
	fmt.Printf("Sum of all possible buttons (part1): %d\n", s)

	seen2 := map[int]bool{}
	pressButtons2(buttons, seen2, 0)

	slices.Collect(maps.Keys(seen2))
	s2 := 0
	for k := range seen2 {
		s2 += k
	}
	fmt.Printf("Sum of all possible numbers (part2): %d\n", s2)
}
