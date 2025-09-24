package util

import (
	"time"

	"example.com/platform/bootup/pkg/constantx"
)

var (
	CSTLocation *time.Location
)

func init() {
	CSTLocation, _ = time.LoadLocation("Asia/Shanghai")
}

func GetCSTDate(t time.Time) string {
	return t.In(CSTLocation).Format(constantx.DateOnlyFormat)
}

func IntoDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
