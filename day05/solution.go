package main

import (
	"strconv"
	"strings"

	"github.com/MrShanks/advent2026/common"
)

func main() {
	common.Run("day05", part1, part2)
}

func part1(lines []string) int {
	buttons := strings.Fields(strings.Join(lines, " "))
	seen := map[int]bool{0: true}
	current := []int{0}
	total := 0
	for range 3 {
		var next []int
		for _, value := range current {
			for _, button := range buttons {
				result := press(value, button[1:len(button)-1])
				if !seen[result] {
					seen[result] = true
					total += result
					next = append(next, result)
				}
			}
		}
		current = next
	}
	return total
}

func press(value int, button string) int {
	switch {
	case button == "bksp":
		return value / 10
	case button == "oct":
		return decimal(strconv.FormatInt(int64(value), 8))
	case button[0] == '*':
		return value * decimal(button[1:])
	case button[0] == '/':
		return value / decimal(button[1:])
	}
	if from, to, ok := strings.Cut(button, "->"); ok {
		return decimal(strings.ReplaceAll(strconv.Itoa(value), from, to))
	}
	return decimal(strconv.Itoa(value) + button)
}

func decimal(digits string) int {
	value, err := strconv.Atoi(digits)
	if err != nil {
		panic(err)
	}
	return value
}

func part2(lines []string) int {
	buttons := strings.Fields(strings.Join(lines, " "))
	seen := [10000]bool{0: true}
	queue := []int{0}
	total := 0
	for i := 0; i < len(queue); i++ {
		for _, button := range buttons {
			result := press(queue[i], button[1:len(button)-1])
			if result >= len(seen) || seen[result] {
				continue
			}
			seen[result] = true
			total += result
			queue = append(queue, result)
		}
	}
	return total
}
