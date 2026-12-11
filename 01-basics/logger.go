package basics

import "fmt"

type LogLevel int

const (
	Debug LogLevel = iota
	Info
	Warn
	Error
)

func (l LogLevel) String() string {
	switch l {
	case Debug:
		return "DEBUG"
	case Info:
		return "INFO"
	case Warn:
		return "WARN"
	case Error:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

func FormatLog(level LogLevel, msg string) string {
	return fmt.Sprintf("[%s] %s", level, msg)
}

func ShouldLog(min, level LogLevel) bool {
	return level >= min
}

func Log(min, level LogLevel, msg string) string {
	if !ShouldLog(min, level) {
		return ""
	}
	return FormatLog(level, msg)
}
