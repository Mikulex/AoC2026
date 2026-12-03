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

	grid := make([][]string, 0)

	for scanner.Scan() {
		grid = append(grid, strings.Split(scanner.Text(), ""))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	sum := 0
	// grid
	for y, line := range grid {
		for x, c := range line {
			if c != "#" {
				continue
			}
			//top leftcorner
			for size := 1; x+size < len(line); size++ {
				if y+size >= len(line) || grid[y][x+size] != "#" || grid[y+size][x] != "#" || grid[y+size][x+size] != "#" {
					continue
				}
				sum += 1
			}
		}
	}
	fmt.Println(sum)
}
