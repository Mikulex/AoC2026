package main

import (
	"aoc2026/aoc"
	"strconv"
	"strings"
)

type button struct {
	mode string
	a    int64
	b    int64
}

type entry struct {
	button button
	num    int64
}

func main() {
	buttons := strings.Split(aoc.SingleLine("demo.txt"), " ")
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
	println(sum(set))

	//part 2
	queue := make([]entry, 0)
	seen := make(map[entry]bool)
	set = make(map[int64]bool)
	for _, b := range buttons {
		queue = append(queue, entry{button: newButton(b), num: 0})
	}
	for ; len(queue) > 0; queue = queue[1:] {
		c := queue[0]
		if !seen[c] {
			seen[c] = true
			res := calc(c.num, c.button)
			if res <= 9999 {
				set[res] = true
				for _, b := range buttons {
					queue = append(queue, entry{button: newButton(b), num: res})
				}
			}
		}
	}
	println(sum(set))
}
func sum(set map[int64]bool) int64 {
	var sum int64 = 0
	for key, _ := range set {
		sum += key
	}
	return sum
}

func newButton(s string) button {
	s = strings.Trim(s, "[]")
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
		return num*10 + b.a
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
