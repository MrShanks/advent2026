package main

import (
	"fmt"
	"strings"

	"github.com/MrShanks/advent2026/common"
)

func main() {
	common.Run("day07", part1, part2)
}

func part1(lines []string) string {
	rules := map[string][]string{}
	for _, line := range lines {
		words := strings.Fields(line)
		rules[words[0]] = words[2:]
	}

	var locate func(string) (float64, float64)
	locate = func(name string) (float64, float64) {
		rule := rules[name]
		var x, y float64
		switch rule[0] {
		case "at":
			fmt.Sscanf(rule[1], "%f,%f", &x, &y)
			return x, y
		case "between":
			ax, ay := locate(rule[1])
			bx, by := locate(rule[3])
			return (ax + bx) / 2, (ay + by) / 2
		default: // offset from another location
			fmt.Sscanf(rule[0], "%f,%f", &x, &y)
			bx, by := locate(rule[2])
			return bx + x, by + y
		}
	}

	x, y := locate("SHOVEL")
	return fmt.Sprintf("%0.f,%0.f", x, y)
}

func part2(lines []string) string {
	//TODO: part2 logic here
	return ""
}
