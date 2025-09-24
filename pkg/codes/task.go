package codes

import "example.com/pkg/go-kit/errorx"

func init() {
	errorx.RegisterHTTP(ErrCreateTaskLessonFinished, 500, "未知错误")
	errorx.RegisterHTTP(ErrCreateTask, 500, "未知错误")
}

const (
	ErrCreateTaskLessonFinished errorx.ErrorCode = iota + 120001
	ErrCreateTask
)
