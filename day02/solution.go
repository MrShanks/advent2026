package main

import (
	"slices"

	"github.com/MrShanks/advent2026/common"
)

func main() {
	common.Run("day02", part1, part2)
}

var scores = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func part1(i []string) int {
	var result int
	start := 'r'
	for _, l := range i[0] {
		dist := (scores[l] - scores[start] + 6) % 6
		if dist == 0 {
			dist = 6
		}
		result += dist
		start = l
	}
	return result
}

func part2(i []string) int {
	var rs []rune
	var os []rune
	var ys []rune
	var gs []rune
	var bs []rune
	var vs []rune

	for _, l := range i[0] {
		switch l {
		case 'r':
			rs = append(rs, l)
		case 'o':
			os = append(os, l)
		case 'y':
			ys = append(ys, l)
		case 'g':
			gs = append(gs, l)
		case 'b':
			bs = append(bs, l)
		case 'v':
			vs = append(vs, l)
		}
	}

	rebuild := slices.Concat(rs, vs, bs, gs, ys, os)

	var result int
	start := 'r'

	for _, l := range rebuild {
		dist := (scores[l] - scores[start] + 6) % 6
		if dist == 0 {
			dist = 6
		}
		result += dist
		start = l
	}
	return result
}
