package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	_, thisFile, _, _ := runtime.Caller(0)
	file, err := os.Open(filepath.Join(filepath.Dir(thisFile), "input.txt"))
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lines := make([]string, 0)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	sum := 0
	for _, l := range lines {
		sum += solve(l)
	}
	fmt.Println(sum)
	fmt.Println(solve(strings.Join(lines, "")))
}

func solve(s string) int {
	//window size
	code := []rune(s)
	for wsize := 1; wsize < len(code); wsize++ {
		pattern := []rune(code[:wsize])
		valid := true

	pattern_check:
		for i := range len(pattern) { // offset size
			letter := '?'
			for off := i; off < len(code); off += len(pattern) {
				if letter == '?' {
					letter = code[off]
				}
				if letter != '?' && code[off] != '?' && letter != code[off] {
					valid = false
					break pattern_check
				}
			}
		}
		if valid {
			return wsize
		}
	} //wsize
	return len(s)
}
