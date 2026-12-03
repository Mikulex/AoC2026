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

	sum_1 := 0
	sum_2 := 0
	// grid
	for y, line := range grid {
		for x, c := range line {
			if c != "#" {
				continue
			}
			//top leftcorner
			for offx := 1; x+offx < len(line); offx++ {
				for offy := 0; y+offy < len(line); offy++ {
					if y+offx+offy >= len(line) ||
						y+offx >= len(line) ||
						y+offy >= len(line) ||
						x-offy < 0 {
						continue
					}

					if grid[y+offy][x+offx] == "#" &&
						grid[y+offx][x-offy] == "#" &&
						grid[y+offx+offy][x+offx-offy] == "#" {
						if(offy == 0) {
							sum_1 += 1
						}
						sum_2 += 1
					}
				}
			}
		}
	}
	fmt.Println(sum_1)
	fmt.Println(sum_2)

}

