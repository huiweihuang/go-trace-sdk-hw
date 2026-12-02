package inject

import (
	"context"

	"go.opentelemetry.io/otel/propagation"
)

type TraceType int
const (
	TraceOpentelemetry = 0
	TraceJaeger = 1
	TraceZipkin = 2
	TraceOpencensus = 3
)

func makeInjector(traceType TraceType, headerName string) (ISpanContextInjector, string) {
	if traceType == TraceJaeger {
		return MakeJaegerInjector(headerName), headerName
	} else if traceType == TraceZipkin {
		return MakeZipkinInjector(headerName), headerName
	} else if traceType == TraceOpencensus {
		return MakeOpencensusInjector(headerName), headerName
	}
	return MakeDefaultInjector(), "traceparent"
}

func BuildTraceHeader(ctx context.Context, traceType TraceType) string {
	mapper := propagation.MapCarrier{}
	injector, key := makeInjector(traceType, "tmpheader")
	injector.Inject(ctx, mapper)
	value, ok := mapper[key]
	if ok {
		return value
	}
	return ""
}