package timex

import (
	"fmt"
	"time"

	basics "github.com/suggejimood/go-learning-journey/01-basics"
)

func FormatLogAt(level basics.LogLevel, msg string, now time.Time) string {
	return fmt.Sprintf("%s [%s] %s", now.Format("2006-01-02 15:04:05"), level, msg)
}
