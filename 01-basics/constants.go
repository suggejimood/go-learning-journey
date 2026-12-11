package basics

import "fmt"

const AppName = "Go-Learning-Journey"
const Version = "1.2.3"
const DefaultPort int = 3000

func AppInfo() string {

	return fmt.Sprintf("%s v%s :%d", AppName, Version, DefaultPort)
}
