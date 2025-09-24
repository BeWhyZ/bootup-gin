package global

import (
	"os"
)

var (
	AppName = "bootup"
)

func init() {
	if appName := os.Getenv("APP"); appName != "" {
		AppName = appName
	}
}
