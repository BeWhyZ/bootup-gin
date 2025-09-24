package util

import (
	"context"
	"encoding/hex"
	"fmt"

	"github.com/grpc-ecosystem/go-grpc-middleware/logging/logrus/ctxlogrus"
	ctxtags "github.com/grpc-ecosystem/go-grpc-middleware/tags"
	"github.com/sirupsen/logrus"
	"go.opencensus.io/trace"
	tracetag "example.com/cc/pkg/trace"
	"example.com/hunter/oc-wrapper/defines"
	"example.com/hunter/oc-wrapper/env"
	"example.com/platform/bootup/env/global"
)

func init() {
}

func TraceIDFromHex(s string) (trace.TraceID, error) {
	var id [16]byte
	b, err := hex.DecodeString(s)
	if err != nil {
		return id, err
	}
	if len(b) != 16 {
		return id, fmt.Errorf("invalid length for TraceID: %d", len(b))
	}
	copy(id[:], b)
	return trace.TraceID(id), nil
}

func SpanIDFromHex(s string) (trace.SpanID, error) {
	var id [8]byte
	b, err := hex.DecodeString(s)
	if err != nil {
		return id, err
	}
	if len(b) != 8 {
		return id, fmt.Errorf("invalid length for SpanID: %d", len(b))
	}
	copy(id[:], b)
	return trace.SpanID(id), nil
}

func MakeTrace(ctx context.Context) context.Context {
	var sc trace.SpanContext
	ctx, span := trace.StartSpanWithRemoteParent(ctx, global.AppName, sc)

	span.AddAttributes(
		trace.StringAttribute(defines.SERVICE_NAME, env.GetServiceName()),
		trace.StringAttribute(defines.SERVICE_KIND, defines.SERVICE_KIND_REDIS),
		trace.StringAttribute(defines.SERVICE_HOST_NAME, env.GetHostName()),
	)

	return ctx
}

func MakeContext(ctx context.Context, fileds map[string]string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	tags := ctxtags.NewTags()
	for k, v := range fileds {
		tags.Set(k, v)
	}
	ctx = ctxtags.SetInContext(ctx, tags)
	logger := logrus.New()
	logger.SetLevel(logrus.GetLevel())
	entry := logrus.NewEntry(logger)
	entry.Level = logger.Level
	ctx = ctxlogrus.ToContext(ctx, entry)

	span := trace.FromContext(ctx)
	tags.Set(tracetag.TagSpanId, span.SpanContext().SpanID)
	tags.Set(tracetag.TagTraceId, span.SpanContext().TraceID)
	return ctx
}

// MakeNewContextFromOldOne creates a new context from an old one, copying the trace and log information
// 如果 oldCtx 有 tracing 信息，则复制它，否则创建新的 tracing 信息
func MakeNewContextFromOldOne(oldCtx context.Context) context.Context {
	if oldCtx == nil {
		oldCtx = context.Background()
	}
	ctx := context.Background()

	// 复制或创建 tracing
	if span := trace.FromContext(oldCtx); span != nil {
		// 如果原 context 有 tracing 信息，复制它
		sc := span.SpanContext()
		ctx, _ = trace.StartSpanWithRemoteParent(ctx, "new-span", sc)
	} else {
		// 如果原 context 没有 tracing 信息，创建新的
		ctx = MakeTrace(ctx)
		// 复制 logrus 初始化logrus格式
		if entry := ctxlogrus.Extract(oldCtx); entry != nil {
			entry.Logger.SetLevel(logrus.GetLevel())
			entry.Logger.SetFormatter(logrus.StandardLogger().Formatter)
			entry.Logger.SetOutput(logrus.StandardLogger().Out)
			ctx = ctxlogrus.ToContext(ctx, entry)
		}
	}

	// 复制 tags
	if tags := ctxtags.Extract(oldCtx); tags != nil {
		ctx = ctxtags.SetInContext(ctx, tags)
	}
	// 复制 logrus
	if entry := ctxlogrus.Extract(oldCtx); entry != nil {
		ctx = ctxlogrus.ToContext(ctx, entry)
	}

	return ctx
}
