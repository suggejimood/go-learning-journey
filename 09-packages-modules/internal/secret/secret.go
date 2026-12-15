// Package secret can only be imported from within 09-packages-modules.
package secret

func Token() string {
	return "s3cr3t-" + suffix()
}

func suffix() string {
	return "2026"
}
