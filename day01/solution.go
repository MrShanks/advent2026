package main

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/MrShanks/advent2026/common"
)

func main() {
	common.Run("day01", part1, part2)
}

type frequency struct {
	val   int
	count int
}

func part1(i []string) int {
	unique := make(map[int]int)

	for _, e := range i {
		val, err := strconv.Atoi(e)
		if err != nil {
			fmt.Println("Horrible thigns have happened: ", err)
		}

		unique[val]++
	}

	var f []frequency

	for k, v := range unique {
		f = append(f, frequency{k, v})
	}

	sort.Slice(f, func(i, j int) bool {
		return f[i].count > f[j].count
	})

	return f[0].val * f[1].val * f[2].val
}

func part2(i []string) int {
	unique := make(map[int]int)

	for _, e := range i {
		val, err := strconv.Atoi(e)
		if err != nil {
			fmt.Println("Horrible thigns have happened: ", err)
		}

		unique[val]++
	}

	var f []frequency

	for k, v := range unique {
		f = append(f, frequency{k, v})
	}

	sort.Slice(f, func(i, j int) bool {
		return f[i].count > f[j].count
	})

	return f[len(f)-1].val * f[len(f)-2].val * f[len(f)-3].val
}
