package inject

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func TestInjector(t *testing.T) {
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{0x01},
		SpanID:  trace.SpanID{0x01},
		TraceFlags: trace.TraceFlags(0x01),
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)

	carrier := propagation.MapCarrier{}
	{
		headerName := "jaegerHeader"
		jaeger := MakeJaegerInjector(headerName)
		jaeger.Inject(ctx, carrier)
		expect := "01000000000000000000000000000000:0100000000000000:0000000000000000:1"
		if carrier.Get(headerName) != expect {
			t.Errorf("test jaeger inject fail. %s expect %s", carrier.Get(headerName), expect)
		}
	}

	{
		headerName := "zipkinHeader"
		zipkin := MakeZipkinInjector(headerName)
		zipkin.Inject(ctx, carrier)
		expect := "01000000000000000000000000000000-0100000000000000-1"
		if carrier.Get(headerName) != expect {
			t.Errorf("test zipkin inject fail. %s expect %s", carrier.Get(headerName), expect)
		}
	}

	{
		headerName := "openHeader"
		opencensus := MakeOpencensusInjector(headerName)
		opencensus.Inject(ctx, carrier)
		expect := "01000000000000000000000000000000/72057594037927936;o=1"
		if carrier.Get(headerName) != expect {
			t.Errorf("test opencensus inject fail. %s expect %s", carrier.Get(headerName), expect)
		}
	}
}