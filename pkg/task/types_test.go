package task

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opencensus.io/trace"
)

func TestInjectToContextAndStartNewSpan(t *testing.T) {
	// 构造一个 TraceSpanContext
	_, parentSpan := trace.StartSpan(context.Background(), "parent")
	defer parentSpan.End()
	sc := parentSpan.SpanContext()

	tctx := &TraceSpanContext{
		TraceID: sc.TraceID.String(),
		SpanID:  sc.SpanID.String(),
	}

	ctx := tctx.InjectToContextAndStartNewSpan(context.Background(), "child-span")
	span := trace.FromContext(ctx)
	require.NotNil(t, span)
	require.Equal(t, sc.TraceID.String(), span.SpanContext().TraceID.String())
	// 新 span id 不等于父 span id
	require.NotEqual(t, sc.SpanID.String(), span.SpanContext().SpanID.String())
}

func TestSetSpanInfoToSelf(t *testing.T) {
	ctx, span := trace.StartSpan(context.Background(), "test-span")
	defer span.End()

	var tctx TraceSpanContext
	tctx.SetSpanInfoToSelf(ctx)

	require.Equal(t, span.SpanContext().TraceID.String(), tctx.TraceID)
	require.Equal(t, span.SpanContext().SpanID.String(), tctx.SpanID)
}
