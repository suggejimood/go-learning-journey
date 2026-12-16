package stringsrunes

import (
	"regexp"
	"strings"
	"testing"
)

var benchValues = strings.Fields(strings.Repeat("alpha beta gamma delta ", 50))

func BenchmarkJoinCSVPlus(b *testing.B) {
	for b.Loop() {
		JoinCSVPlus(benchValues)
	}
}

func BenchmarkJoinCSVBuilder(b *testing.B) {
	for b.Loop() {
		JoinCSVBuilder(benchValues)
	}
}

func BenchmarkEmailPackageLevelRegexp(b *testing.B) {
	for b.Loop() {
		IsValidEmail("mehmet@site.com.tr")
	}
}

func BenchmarkEmailCompileEveryCall(b *testing.B) {
	for b.Loop() {
		re := regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
		re.MatchString("mehmet@site.com.tr")
	}
}
