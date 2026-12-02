package httpservertrace

import (
	"context"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

var _ propagation.TextMapPropagator = onlyExtractPropagator{}

type onlyExtractPropagator struct {
	headerNames []string
	extractor   ISpanContextExtractor
}

func (p onlyExtractPropagator) Inject(ctx context.Context, carrier propagation.TextMapCarrier) {
	// nothing here
}

func (p onlyExtractPropagator) Extract(ctx context.Context, carrier propagation.TextMapCarrier) context.Context {
	sc := p.extractor.Extract(carrier)
	if sc == nil || !sc.IsValid() {
		return ctx
	}
	return trace.ContextWithRemoteSpanContext(ctx, *sc)
}

func (p onlyExtractPropagator) Fields() []string {
	return p.headerNames
}

// MakeExtractPropagator 创建只实现Extract的propagator
func MakeExtractPropagator(extractor ISpanContextExtractor, headerKeys ...string) propagation.TextMapPropagator {
	return onlyExtractPropagator{
		extractor: extractor,
		headerNames: headerKeys,
	}
}