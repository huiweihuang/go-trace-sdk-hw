package inject

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func TestBuilder(t *testing.T) {
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{0x01},
		SpanID:  trace.SpanID{0x01},
		TraceFlags: trace.TraceFlags(0x01),
	})
	ctx := trace.ContextWithRemoteSpanContext(context.Background(), sc)
	str := BuildTraceHeader(ctx, TraceJaeger)
	if str != "01000000000000000000000000000000:0100000000000000:0000000000000000:1" {
		t.Errorf("test builder fail. expect: %s but %s", "01000000000000000000000000000000:0100000000000000:0000000000000000:1", str)
	}
}