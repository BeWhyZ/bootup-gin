package task

import (
	"context"

	"example.com/platform/bootup/util"
	"go.opencensus.io/trace"
)

type (
	TraceSpanContext struct {
		SpanID  string `json:"span_id,omitempty"`
		TraceID string `json:"trace_id,omitempty"`
	}

	CourseUpdatedPayload struct {
		VersionTimestampUsec int64 `json:"version_timestamp_usec"`
		HasNewLesson         bool  `json:"has_new_lesson"`
		TraceSpanContext
	}
)

func (t *TraceSpanContext) InjectToContextAndStartNewSpan(ctx context.Context, spanName string) context.Context {
	var sc trace.SpanContext
	traceID, err1 := util.TraceIDFromHex(t.TraceID)
	spanID, err2 := util.SpanIDFromHex(t.SpanID)
	if err1 == nil {
		sc.TraceID = traceID
	}
	if err2 == nil {
		sc.SpanID = spanID
	}
	ctx, _ = trace.StartSpanWithRemoteParent(ctx, spanName, sc)
	ctx = util.MakeContext(ctx, nil)
	return ctx
}

func (t *TraceSpanContext) SetSpanInfoToSelf(ctx context.Context) {
	span := trace.FromContext(ctx)
	if span == nil {
		return
	}
	t.SpanID = span.SpanContext().SpanID.String()
	t.TraceID = span.SpanContext().TraceID.String()
}
