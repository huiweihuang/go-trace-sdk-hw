package inject

import (
	"context"

	"go.opentelemetry.io/otel/propagation"
)

var _ propagation.TextMapPropagator = onlyInjectPropagator{}

// MakeInjectPropagator 创建只实现Inject的propagator
func MakeInjectPropagator(injector ISpanContextInjector, headerKeys ...string) propagation.TextMapPropagator {
	return onlyInjectPropagator{
		injector: injector,
		headerNames: headerKeys,
	}
}

type onlyInjectPropagator struct {
	headerNames []string
	injector ISpanContextInjector
}

func (p onlyInjectPropagator) Inject(ctx context.Context, carrier propagation.TextMapCarrier) {
	p.injector.Inject(ctx, carrier)
}

func (p onlyInjectPropagator) Extract(ctx context.Context, carrier propagation.TextMapCarrier) context.Context {
	// nothing to do
	return ctx
}

func (p onlyInjectPropagator) Fields() []string {
	return p.headerNames
}