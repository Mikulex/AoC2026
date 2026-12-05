package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

type button struct {
	mode string
	a    int64
	b    int64
}

func main() {
	_, thisFile, _, _ := runtime.Caller(0)
	file, _ := os.ReadFile(filepath.Join(filepath.Dir(thisFile), "input.txt"))
	buttons := strings.Split(string(file), " ")
	set := make(map[int64]bool)

	for _, b1 := range buttons {
		for _, b2 := range buttons {
			for _, b3 := range buttons {
				var num int64 = 0
				num = calc(num, newButton(b1))
				num = calc(num, newButton(b2))
				num = calc(num, newButton(b3))
				set[num] = true
			}
		}
	}
	var sum int64 = 0
	list := make([]int64, 0)
	for key, _ := range set {
		list = append(list, key)
		sum += key
	}
	slices.Sort(list)
	fmt.Printf("%v", list)
	println(sum)
}

func newButton(s string) button {
	s = strings.ReplaceAll(s, "[", "")
	s = strings.ReplaceAll(s, "]", "")
	switch {
	case s == "bksp":
		return button{mode: "bksp"}
	case s == "oct":
		return button{mode: "oct"}
	case strings.HasPrefix(s, "*"):
		s = strings.ReplaceAll(s, "*", "")
		res, _ := strconv.Atoi(s)
		return button{mode: "mult", a: int64(res)}
	case strings.HasPrefix(s, "/"):
		s = strings.ReplaceAll(s, "/", "")
		res, _ := strconv.Atoi(s)
		return button{mode: "div", a: int64(res)}
	case strings.Contains(s, "->"):
		nums := strings.Split(s, "->")
		a, _ := strconv.ParseInt(nums[0], 10, 0)
		b, _ := strconv.ParseInt(nums[1], 10, 0)
		return button{mode: "->", a: a, b: b}
	default:
		res, err := strconv.ParseInt(s, 10, 0)
		if err != nil {
			panic(err)
		}
		return button{mode: "app", a: res}
	}
}

func calc(num int64, b button) int64 {
	switch b.mode {
	case "app":
		s := strconv.FormatInt(num, 10)
		s = s + strconv.FormatInt(b.a, 10)
		res, _ := strconv.Atoi(s)
		return int64(res)
	case "oct":
		res, _ := strconv.Atoi(strconv.FormatInt(num, 8))
		return int64(res)
	case "mult":
		return num * b.a
	case "div":
		return num / b.a
	case "bksp":
		s := strconv.FormatInt(num, 10)
		if len(s) == 1 {
			return 0
		} else {
			res, _ := strconv.Atoi(s[:len(s)-1])
			return int64(res)
		}
	case "->":
		s := strconv.FormatInt(num, 10)
		s = strings.ReplaceAll(s, strconv.FormatInt(b.a, 10), strconv.FormatInt(b.b, 10))
		res, _ := strconv.Atoi(s)
		return int64(res)
	default:
		panic("no conv found")
	}
}
