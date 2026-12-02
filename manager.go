package trace_sdk

import (
	"context"
	"os"

	"github.com/huiweihuang/go-trace-sdk-hw/exporter"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"
	otelSdkTrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
)

type IProvider interface {
	GetTracerProvider() trace.TracerProvider
	Shutdown(ctx context.Context) error
	Tracer() trace.Tracer
	GetCurrentTraceId(context.Context) string
}

func Start(cfg Config, opts ...otelSdkTrace.TracerProviderOption) (IProvider, error) {
	tOpts := make([]otelSdkTrace.TracerProviderOption, 0, len(opts)+2)
	// 根据config 构建 exporter 和 resource options
	var tExporter *exporter.LogExporter
	var err error
	applyDefault(&cfg)
	if cfg.Rotate {
		tExporter, err = exporter.New(
			exporter.WithRotate(cfg.TraceOutput, exporter.RotateOption{
				MaxAge:       cfg.MaxAge,
				RotationTime: cfg.RotationTime,
			}),
			exporter.WithFormatterCamel(cfg.TimestampUnit),
		)
	} else if cfg.TraceOutput != "" {
		tExporter, err = exporter.New(
			exporter.WithOutput(cfg.TraceOutput),
			exporter.WithFormatterCamel(cfg.TimestampUnit),
		)
	} else if cfg.TraceWriter != nil {
		tExporter, err = exporter.New(
			exporter.WithWriter(cfg.TraceWriter),
			exporter.WithFormatterCamel(cfg.TimestampUnit),
		)
	} else {
		tExporter, err = exporter.New(
			exporter.WithOutput("stdout"),
			exporter.WithFormatterCamel(cfg.TimestampUnit),
		)
	}
	if err != nil {
		return nil, err
	}
	tOpts = append(tOpts, otelSdkTrace.WithBatcher(tExporter))

	hostName, _ := os.Hostname()
	tRes, _ := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(cfg.ServiceName),
			semconv.ServiceNamespaceKey.String(cfg.ServiceNamespace),
			semconv.ServiceVersionKey.String(cfg.ServiceVersion),
			semconv.HostNameKey.String(hostName),
			attribute.String("deployment.environment", cfg.Environment),
			attribute.String("otlp.name", "go-trace-sdk"),
			attribute.String("otlp.version", Version()),
		),
	)
	tOpts = append(tOpts, otelSdkTrace.WithResource(tRes))
	tOpts = append(tOpts, opts...)
	traceProvider := otelSdkTrace.NewTracerProvider(tOpts...)

	provider := providerProxy{
		tracerProvider: traceProvider,
		tracer:         traceProvider.Tracer(instrumentationName, trace.WithInstrumentationVersion(SemVersion())),
	}

	return &provider, nil
}

type providerProxy struct {
	tracerProvider trace.TracerProvider
	tracer         trace.Tracer
}

func (p *providerProxy) GetTracerProvider() trace.TracerProvider {
	return p.tracerProvider
}

func (p *providerProxy) Shutdown(ctx context.Context) error {
	if p.tracerProvider != nil {
		if provider, ok := p.tracerProvider.(*otelSdkTrace.TracerProvider); ok {
			return provider.Shutdown(ctx)
		}
	}
	return nil
}

func (p *providerProxy) Tracer() trace.Tracer {
	return p.tracer
}

func (p *providerProxy) GetCurrentTraceId(ctx context.Context) string {
	return GetCurrentTraceId(ctx)
}
