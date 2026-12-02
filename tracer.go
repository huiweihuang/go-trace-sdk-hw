package trace_sdk

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	otelSdkTrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

const (
	instrumentationName = "github.com/huiweihuang/go-trace-sdk-hw"
)

// 创建全局TraceProvider，并创建全局Tracer
func StartGlobal(cfg Config, opts ...otelSdkTrace.TracerProviderOption) error {
	p, err := Start(cfg, opts...)
	if err != nil {
		return err
	}
	otel.SetTracerProvider(p.GetTracerProvider())
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	return nil
}

// 获取全局TraceProvider
func GetGlobalTracerProvider() trace.TracerProvider {
	return otel.GetTracerProvider()
}

// 按顺序关闭span
func ShutdownGlobal(ctx context.Context) error {
	tp := otel.GetTracerProvider()
	if tp != nil {
		if provider, ok := tp.(*otelSdkTrace.TracerProvider); ok {
			return provider.Shutdown(ctx)
		}
	}
	return nil
}

// 返回全局Tracer
func GlobalTracer() trace.Tracer {
	return otel.GetTracerProvider().Tracer(instrumentationName)
}

func GetCurrentTraceId(ctx context.Context) string {
	sc := trace.SpanContextFromContext(ctx)
	if sc.IsValid() {
		return sc.TraceID().String()
	}
	return ""
}

func GetCurrentTrace(ctx context.Context) trace.SpanContext {
	sc := trace.SpanContextFromContext(ctx)
	return sc
}
