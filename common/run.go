package common

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Run loads the selected input once and runs the requested parts.
func Run[A, B any](day string, part1 func([]string) A, part2 func([]string) B) {
	sample := flag.Bool("sample", false, "use sample.txt")
	input := flag.String("input", "", "read input from this file")
	part := flag.Int("part", 0, "run part 1 or 2 (default 0 runs both)")
	timing := flag.Bool("time", false, "show how long each solution function took")
	copyAnswer := flag.Bool("copy", false, "copy the selected answer to the macOS clipboard")
	flag.Parse()
	if *part < 0 || *part > 2 || flag.NArg() != 0 || (*sample && *input != "") {
		flag.Usage()
		os.Exit(2)
	}
	if *copyAnswer && *part == 0 {
		fmt.Fprintln(os.Stderr, "-copy requires -part 1 or -part 2")
		os.Exit(2)
	}

	filename := *input
	if filename == "" {
		name := "input.txt"
		if *sample {
			name = "sample.txt"
		}
		filename = filepath.Join(day, name)
	}

	lines := ReadInput(filename)
	if *part == 0 || *part == 1 {
		runPart(1, part1, slices.Clone(lines), *timing, *copyAnswer)
	}
	if *part == 0 || *part == 2 {
		runPart(2, part2, lines, *timing, *copyAnswer)
	}
}

func runPart[T any](number int, solve func([]string) T, lines []string, timing, copyAnswer bool) {
	start := time.Now()
	result := solve(lines)
	elapsed := time.Since(start)
	answer := fmt.Sprint(result)
	fmt.Printf("Part %d: %s\n", number, answer)
	if timing {
		fmt.Printf("Part %d time: %s\n", number, elapsed)
	}
	if copyAnswer {
		command := exec.Command("pbcopy")
		command.Stdin = strings.NewReader(answer)
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Could not copy answer: %v\n", err)
			os.Exit(1)
		}
	}
}
