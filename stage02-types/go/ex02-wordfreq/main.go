package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

type pair struct {
	word  string
	count int
}

func topK(text string, k int) []pair {
	if k <= 0 {
		return nil
	}
	freq := make(map[string]int)
	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		word := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, scanner.Text())
		if word != "" {
			freq[word]++
		}
	}
	pairs := make([]pair, 0, len(freq))
	for w, c := range freq {
		pairs = append(pairs, pair{w, c})
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		if c := b.count - a.count; c != 0 {
			return c
		}
		return strings.Compare(a.word, b.word)
	})
	return pairs[:min(k, len(pairs))]
}

func main() {
	text := "Go is simple. Go is fast, and Go is fun!"
	if len(os.Args) > 1 {
		text = strings.Join(os.Args[1:], " ")
	}
	for i, p := range topK(text, 3) {
		fmt.Printf("%d. %s: %d\n", i+1, p.word, p.count)
	}
}
