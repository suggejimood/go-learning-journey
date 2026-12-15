package packagesmodules

var initLog []string

var _ = record("package level variable")

func record(step string) string {
	initLog = append(initLog, step)
	return step
}

func init() {
	record("init 1")
}

func init() {
	record("init 2")
}

func InitOrder() []string {
	return append([]string(nil), initLog...)
}
