package tracex

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"

	"github.com/getsentry/raven-go"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"example.com/cc/pkg/api/log"
	"example.com/cc/pkg/context/tag"
	"example.com/platform/bootup/util"
)

type ITraceX interface {
	Err() error
	Report()
	Wrap(err error, message string) ITraceX
	Wrapf(err error, format string, args ...interface{}) ITraceX
	WithMessage(err error, message string) ITraceX
	WithMessagef(err error, format string, args ...interface{}) ITraceX
	SetErr(err error) ITraceX
	// 将context中的数据合并到fields中去，返回一个新的entry
	WithContext(ctx context.Context) ITraceX

	WithField(key string, value interface{}) ITraceX
	WithJson(key string, value interface{}) ITraceX
	WithFields(fields logrus.Fields) ITraceX
	WithError(err error) ITraceX

	Debugf(format string, args ...interface{}) ITraceX
	Infof(format string, args ...interface{}) ITraceX
	Printf(format string, args ...interface{}) ITraceX
	Warnf(format string, args ...interface{}) ITraceX
	Warningf(format string, args ...interface{}) ITraceX
	Errorf(format string, args ...interface{}) ITraceX
	Fatalf(format string, args ...interface{}) ITraceX
	Panicf(format string, args ...interface{}) ITraceX

	Debug(args ...interface{}) ITraceX
	Info(args ...interface{}) ITraceX
	Print(args ...interface{}) ITraceX
	Warn(args ...interface{}) ITraceX
	Warning(args ...interface{}) ITraceX
	Error(args ...interface{}) ITraceX
	Fatal(args ...interface{}) ITraceX
	Panic(args ...interface{}) ITraceX
}

// LogFields 存储日志字段的不可变结构体
type LogFields struct {
	fields map[string]interface{}
	err    error
}

// copyFields 创建字段的深拷贝（用于并发安全）
func (lf LogFields) copyFields() map[string]interface{} {
	if lf.fields == nil {
		return make(map[string]interface{})
	}
	copied := make(map[string]interface{}, len(lf.fields))
	for k, v := range lf.fields {
		copied[k] = v
	}
	return copied
}

// newLogFields 创建新的 LogFields 实例
func newLogFields() LogFields {
	return LogFields{
		fields: make(map[string]interface{}),
	}
}

// withField 返回包含新字段的 LogFields 副本
func (lf LogFields) withField(key string, value interface{}) LogFields {
	newFields := lf.copyFields()
	newFields[key] = value
	return LogFields{
		fields: newFields,
		err:    lf.err,
	}
}

// withFields 返回包含多个新字段的 LogFields 副本
func (lf LogFields) withFields(fields map[string]interface{}) LogFields {
	newFields := lf.copyFields()
	for k, v := range fields {
		newFields[k] = v
	}
	return LogFields{
		fields: newFields,
		err:    lf.err,
	}
}

// withError 返回包含错误的 LogFields 副本
func (lf LogFields) withError(err error) LogFields {
	newFields := lf.copyFields()
	return LogFields{
		fields: newFields,
		err:    err,
	}
}

// 全局基础 logger，线程安全的
var (
	baseLoggerMu sync.RWMutex
)

func Extract(ctx context.Context) ITraceX {
	// 不在这里获取调用者信息，而是在实际日志输出时获取
	fields := newLogFields()

	return &tracex{
		logFields: fields,
		ctx:       ctx,
	}
}

func NewLogger() ITraceX {
	// 使用context.Background()创建基础logger
	// 在实际使用时会通过WithContext方法注入具体的请求context
	return Extract(context.Background())
}

// 利用LogFields的浅拷贝，确保With*操作返回的都是新示例，来保证并发安全
type tracex struct {
	logFields LogFields       // 不可变的日志字段
	ctx       context.Context // 关联的 context
}

// buildLogEntry 根据当前字段和 context 构建 logrus.Entry（延迟构建）
func (t *tracex) buildLogEntry() *logrus.Entry {
	var l *logrus.Entry

	// 尝试从 context 中提取 logger
	if tag.Has(t.ctx) {
		l = log.Extract(t.ctx)
	}

	// 如果没有从 context 中获取到有效的 logger，使用标准 logger
	if l == nil {
		l = logrus.NewEntry(logrus.StandardLogger())
	}

	// 复制当前字段
	allFields := make(logrus.Fields)
	for k, v := range t.logFields.fields {
		allFields[k] = v
	}

	// 使用固定的调用深度获取调用者信息（参考 Kratos 设计）
	// 调用栈：buildLogEntry() -> Info/Error/Debug等方法 -> 用户代码
	pc, file, line, ok := runtime.Caller(2)
	if ok {
		f := runtime.FuncForPC(pc)
		if f != nil {
			// 同时记录函数名和文件位置，提供更完整的信息
			allFields["function"] = f.Name()
			// 高性能路径简化：保留最后3层目录结构
			// 变成：bootup/pkg/tracex/tracex.go
			slashCount := 0
			for i := len(file) - 1; i >= 0; i-- {
				if file[i] == '/' {
					slashCount++
					if slashCount == 3 {
						file = file[i+1:]
						break
					}
				}
			}
			allFields["caller"] = fmt.Sprintf("%s:%d", file, line)
		}
	}

	// 应用所有字段
	if len(allFields) > 0 {
		l = l.WithFields(allFields)
	}

	// 应用错误
	if t.logFields.err != nil {
		l = l.WithError(t.logFields.err)
	}

	return l
}

func (t *tracex) Err() error {
	return t.logFields.err
}

func (t *tracex) Report() {
	CaptureError(t.logFields.err, util.StringifyMap(t.logFields.fields))
}

func (t *tracex) Wrap(err error, message string) ITraceX {
	return t.SetErr(errors.Wrap(err, message))
}

func (t *tracex) Wrapf(err error, format string, args ...interface{}) ITraceX {
	return t.SetErr(errors.Wrapf(err, format, args...))
}

func (t *tracex) WithMessage(err error, message string) ITraceX {
	return t.SetErr(errors.WithMessage(err, message))
}

func (t *tracex) WithMessagef(err error, format string, args ...interface{}) ITraceX {
	return t.SetErr(errors.WithMessagef(err, format, args...))
}

func (t *tracex) SetErr(err error) ITraceX {
	return &tracex{
		logFields: t.logFields.withError(err),
		ctx:       t.ctx,
	}
}

func (t *tracex) WithJson(key string, value interface{}) ITraceX {
	data, _ := json.Marshal(value)
	return &tracex{
		logFields: t.logFields.withField(key, string(data)),
		ctx:       t.ctx,
	}
}

func (t *tracex) WithField(key string, value interface{}) ITraceX {
	return &tracex{
		logFields: t.logFields.withField(key, value),
		ctx:       t.ctx,
	}
}

func (t *tracex) WithFields(fields logrus.Fields) ITraceX {
	return &tracex{
		logFields: t.logFields.withFields(map[string]interface{}(fields)),
		ctx:       t.ctx,
	}
}

func (t *tracex) WithError(err error) ITraceX {
	return t.SetErr(err)
}

// WithContext 返回一个新的tracex实例，包含ctx中的信息，确保并发安全
func (t *tracex) WithContext(ctx context.Context) ITraceX {
	return &tracex{
		logFields: t.logFields,
		ctx:       ctx,
	}
}
func (t *tracex) Debugf(format string, args ...interface{}) ITraceX {
	t.buildLogEntry().Debugf(format, args...)
	return t
}

func (t *tracex) Infof(format string, args ...interface{}) ITraceX {
	t.buildLogEntry().Infof(format, args...)
	return t
}

func (t *tracex) Printf(format string, args ...interface{}) ITraceX {
	t.buildLogEntry().Printf(format, args...)
	return t
}

func (t *tracex) Warnf(format string, args ...interface{}) ITraceX {
	t.buildLogEntry().Warnf(format, args...)
	return t
}

func (t *tracex) Warningf(format string, args ...interface{}) ITraceX {
	t.buildLogEntry().Warningf(format, args...)
	return t
}

func (t *tracex) Errorf(format string, args ...interface{}) ITraceX {
	t.buildLogEntry().Errorf(format, args...)
	return t
}

func (t *tracex) Fatalf(format string, args ...interface{}) ITraceX {
	t.buildLogEntry().Fatalf(format, args...)
	return t
}

func (t *tracex) Panicf(format string, args ...interface{}) ITraceX {
	t.buildLogEntry().Panicf(format, args...)
	return t
}

func (t *tracex) Debug(args ...interface{}) ITraceX {
	t.buildLogEntry().Debug(args...)
	return t
}

func (t *tracex) Info(args ...interface{}) ITraceX {
	t.buildLogEntry().Info(args...)
	return t
}

func (t *tracex) Print(args ...interface{}) ITraceX {
	t.buildLogEntry().Print(args...)
	return t
}

func (t *tracex) Warn(args ...interface{}) ITraceX {
	t.buildLogEntry().Warn(args...)
	return t
}

func (t *tracex) Warning(args ...interface{}) ITraceX {
	t.buildLogEntry().Warning(args...)
	return t
}

func (t *tracex) Error(args ...interface{}) ITraceX {
	t.buildLogEntry().Error(args...)
	return t
}

func (t *tracex) Fatal(args ...interface{}) ITraceX {
	t.buildLogEntry().Fatal(args...)
	return t
}

func (t *tracex) Panic(args ...interface{}) ITraceX {
	t.buildLogEntry().Panic(args...)
	return t
}

func CaptureError(err error, captureTags map[string]string) string {
	if err == nil {
		return ""
	}

	packet := raven.NewPacket(err.Error(), raven.NewException(err, raven.GetOrNewStacktrace(err, 1, 3, nil)))
	eventID, _ := raven.Capture(packet, captureTags)
	return eventID
}

func ErrorFilter(_ error) bool {
	return true
}
