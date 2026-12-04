package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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

	for _, code_s := range lines {
		//window size
		code := []rune(code_s)
		found := false
		for wsize := 1; wsize < len(code) && !found; wsize++ {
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
				sum += wsize
				fmt.Println(string(code), string(pattern), wsize)
				found = true
			}
		} //wsize
		if !found {
			sum += len(code_s)
			println(code_s, code_s, len(code_s))
		}
	} //lines
	fmt.Println(sum)
}
