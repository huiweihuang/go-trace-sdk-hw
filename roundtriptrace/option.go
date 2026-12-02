package roundtriptrace

import (
	"net/http"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"github.com/huiweihuang/go-trace-sdk-hw/inject"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
)

type config struct {
	transport         http.RoundTripper
	attributes        []attribute.KeyValue
	propagators       []propagation.TextMapPropagator
	cachedPropagator  propagation.TextMapPropagator
	dynamicPropagator func(*http.Request) propagation.TextMapPropagator
	allowMethods      map[string]bool
	provider          trace_sdk.IProvider
}

func (cfg *config) Propagator() propagation.TextMapPropagator {
	if cfg.cachedPropagator != nil {
		return cfg.cachedPropagator
	}
	size := len(cfg.propagators)
	if size == 0 {
		return nil
	} else if size == 1 {
		cfg.cachedPropagator = cfg.propagators[0]
	} else {
		cfg.cachedPropagator = propagation.NewCompositeTextMapPropagator(cfg.propagators...)
	}
	return cfg.cachedPropagator
}

func (cfg *config) AddPropagator(p propagation.TextMapPropagator) {
	cfg.propagators = append(cfg.propagators, p)
	cfg.cachedPropagator = nil
}

type Option func(*config)

// 使用指定的RoundTripper执行http事务
func WithTransport(transport http.RoundTripper) Option {
	return func(c *config) {
		c.transport = transport
	}
}

// 添加数据库类型名称
func WithDBSystem(systemName string) Option {
	return func(c *config) {
		c.attributes = append(c.attributes, semconv.DBSystemKey.String(systemName))
	}
}

// 添加trace上报属性
func WithKeyValue(kv attribute.KeyValue) Option {
	return func(c *config) {
		c.attributes = append(c.attributes, kv)
	}
}

func WithProvider(provider trace_sdk.IProvider) Option {
	return func(c *config) {
		c.provider = provider
	}
}

// 使用 指定 propagator
func WithPropagator(p propagation.TextMapPropagator) Option {
	return func(c *config) {
		c.AddPropagator(p)
	}
}

// 使用opentelemetry默认的propagator
func WithDefaultPropagator() Option {
	return WithPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
}

// 使用jaeger协议propagator
func WithJaegerPropagator(headerKey string) Option {
	injector := inject.MakeJaegerInjector(headerKey)
	return WithPropagator(inject.MakeInjectPropagator(injector, headerKey))
}

// 使用zipkin协议propagator
func WithZipkinPropagator(headerKey string) Option {
	injector := inject.MakeZipkinInjector(headerKey)
	return WithPropagator(inject.MakeInjectPropagator(injector, headerKey))
}

// 使用opencensus协议propagator
func WithOpencensusPropagator(headerKey string) Option {
	injector := inject.MakeOpencensusInjector(headerKey)
	return WithPropagator(inject.MakeInjectPropagator(injector, headerKey))
}

// 根据请求信息决定使用何种propagator; 会优先使用该选项决定的propagator，如果提供的函数返回nil，则使用With{XXX}Propagator指定的固定的接口
func WithDynamicPropagator(f func(*http.Request) propagation.TextMapPropagator) Option {
	return func(c *config) {
		c.dynamicPropagator = f
	}
}

func WithHeadRequest() Option {
	return func(c *config) {
		c.allowMethods["HEAD"] = true
	}
}

func WithOptionsRequest() Option {
	return func(c *config) {
		c.allowMethods["OPTIONS"] = true
	}
}
