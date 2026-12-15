package generics

import (
	"cmp"
	"maps"
	"slices"
)

type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func SortedPairs[K cmp.Ordered, V any](m map[K]V) []Pair[K, V] {
	pairs := make([]Pair[K, V], 0, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		pairs = append(pairs, Pair[K, V]{Key: k, Value: m[k]})
	}
	return pairs
}
