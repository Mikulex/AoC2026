package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
)

type entry struct {
	id    string
	count int
}

func main() {
	_, thisFile, _, _ := runtime.Caller(0)
	file, _ := os.Open(filepath.Join(filepath.Dir(thisFile), "input.txt"))

	defer file.Close()

	scanner := bufio.NewScanner(file)

	counts := make(map[string]int)

	for scanner.Scan() {
		text := scanner.Text()
		cur := counts[text]
		counts[text] = cur + 1
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	items := make([]entry, 0, len(counts))

	for key, val := range counts {
		items = append(items, entry{id: key, count: val})

	}
	slices.SortFunc(items, func(a, b entry) int {
		return cmp.Compare(b.count, a.count)
	})

	result1 := 1
	result2 := 1
	for i := range 3 {
		num, _ := strconv.Atoi(items[i].id)
		result1 *= num
		num2, _ := strconv.Atoi(items[len(items)-i-1].id)
		result2 *= num2
	}
	
	fmt.Println(result1)
	fmt.Println(result2)
}
