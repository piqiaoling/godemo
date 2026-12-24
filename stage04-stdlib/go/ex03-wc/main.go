package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
)

type counted struct {
	word  string
	count int
}

// countWords 按行读取 r，逐行拆分统计，不把整个文件读入内存。
func countWords(r io.Reader, top int) ([]counted, error) {
	freq := make(map[string]int)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		for _, field := range strings.FieldsFunc(scanner.Text(), func(c rune) bool {
			return !unicode.IsLetter(c) && !unicode.IsDigit(c)
		}) {
			freq[strings.ToLower(field)]++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	items := make([]counted, 0, len(freq))
	for w, n := range freq {
		items = append(items, counted{w, n})
	}
	slices.SortFunc(items, func(a, b counted) int {
		if c := b.count - a.count; c != 0 {
			return c
		}
		return strings.Compare(a.word, b.word)
	})
	if top > 0 && top < len(items) {
		items = items[:top]
	}
	return items, nil
}

func main() {
	top := flag.Int("top", 10, "只显示前 N 个词，0 表示全部")
	flag.Parse()
	var r io.Reader
	if flag.NArg() == 0 || flag.Arg(0) == "-" {
		r = os.Stdin
	} else {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		r = f
	}
	items, err := countWords(r, *top)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, item := range items {
		fmt.Printf("%s\t%d\n", item.word, item.count)
	}
}
