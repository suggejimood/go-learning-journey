package stringsrunes

import "strings"

func JoinCSVPlus(values []string) string {
	result := ""

	for i, v := range values {
		if i > 0 {
			result += ","
		}
		result += v
	}

	return result
}

func JoinCSVBuilder(values []string) string {
	var b strings.Builder

	for i, v := range values {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(v)
	}

	return b.String()
}
