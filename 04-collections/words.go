package collections

import (
	"maps"
	"slices"
)

func WordFrequency(words []string) map[string]int {
	freq := make(map[string]int)

	for _, w := range words {
		freq[w]++
	}

	return freq
}

func SortedKeys(m map[string]int) []string {
	return slices.Sorted(maps.Keys(m))
}

func GroupByLength(words []string) map[int][]string {
	groups := make(map[int][]string)

	for _, w := range words {
		n := len([]rune(w))
		groups[n] = append(groups[n], w)
	}

	return groups
}
