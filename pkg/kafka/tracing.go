package kafka

import (
	"context"
	"fmt"

	"go.opencensus.io/trace"
	"example.com/cc/pkg/context/tag"
	tracetag "example.com/cc/pkg/trace"
	"example.com/hunter/oc-wrapper/defines"
	"example.com/hunter/oc-wrapper/env"
)

const (
	TRACING_SERIVCE_KIND_KAFKA = "kafka"
	TRACING_ERROR_TAG          = "error"
	TRACING_ERROR_MESSAGE_TAG  = "msg"
)

func spanName(cm *ConsumerManager) string {
	return fmt.Sprintf("Recv.%s", cm.messageConsumerName)
}

func startSpan(ctx context.Context, cm *ConsumerManager) (context.Context, *trace.Span) {
	ctx, span := trace.StartSpan(ctx, spanName(cm))
	// Decorate span & context(for logging)
	span.AddAttributes(
		trace.StringAttribute(defines.SERVICE_NAME, env.GetServiceName()),
		trace.StringAttribute(defines.SERVICE_KIND, TRACING_SERIVCE_KIND_KAFKA),
		trace.StringAttribute(defines.SERVICE_HOST_NAME, env.GetHostName()),
	)
	sc := span.SpanContext()
	nctx, tags := tag.Extract(ctx)
	tags.Set(tracetag.TagTraceId, sc.TraceID)
	tags.Set(tracetag.TagSpanId, sc.SpanID)
	return nctx, span
}
