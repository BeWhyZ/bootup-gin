package constantx

import (
	"os"
)

// Constants
const (
	AppName = "bootup"

	LoggerTimestampFormat = "2006-01-02 15:04:05.999"
	DateTimeFormat        = "2006-01-02 15:04:05"
	DateOnlyFormat        = "2006-01-02"
	TimeOnlyFormat        = "15:04:05"
	Rfc3339               = "2006-01-02T15:04:05Z07:00"

	DefaultRPCTimeout = 3 // 3 seconds
	ExtraKey          = "x-extra"
	TokenKey          = "Authorization"
)

func GetAppName() string {
	appName := os.Getenv("APP_NAME")
	if len(appName) == 0 {
		return AppName
	}
	return appName
}

// todo 检查protobuf的enum 和constant 对应
func init() {

}

type Comparable interface {
	comparable
}
