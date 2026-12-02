package httpservertrace

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"github.com/huiweihuang/go-trace-sdk-hw/inject"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	propagators       []propagation.TextMapPropagator
	linkExtractors    []SpanLinkExtract
	withHeaders       []string
	serverName        string
	routeName         string
	cachedPropagator  propagation.TextMapPropagator
	allowMethods      map[string]bool
	provider          trace_sdk.IProvider
	injectPropagators []propagation.TextMapPropagator
	cachedInjector    propagation.TextMapPropagator
	dynamicInjector   func(*http.Request) propagation.TextMapPropagator
	excludeUrls       map[string]bool
}

func (c Config) ServerName() string {
	return c.serverName
}

func (c Config) RouterName() string {
	return c.routeName
}

func (c *Config) Provider() trace_sdk.IProvider {
	return c.provider
}

func (c *Config) Propagator() propagation.TextMapPropagator {
	if c.cachedPropagator != nil {
		return c.cachedPropagator
	}
	size := len(c.propagators)
	if size == 0 {
		c.cachedPropagator = otel.GetTextMapPropagator()
	} else if size == 1 {
		c.cachedPropagator = c.propagators[0]
	} else {
		c.cachedPropagator = propagation.NewCompositeTextMapPropagator(c.propagators...)
	}
	return c.cachedPropagator
}

func (c *Config) AddPropagator(p propagation.TextMapPropagator) {
	c.propagators = append(c.propagators, p)
	c.cachedPropagator = nil
}

func (c *Config) ContainsAllowMethod(method string) bool {
	methodUpper := strings.ToUpper(method)
	if allow, ok := c.allowMethods[methodUpper]; ok && allow {
		return true
	}
	return false
}

func (c *Config) IsExcluedUrl(url string) bool {
	if _, ok := c.excludeUrls[url]; ok {
		return true
	}
	return false
}

func (c *Config) Injector() propagation.TextMapPropagator {
	if c.cachedInjector != nil {
		return c.cachedInjector
	}
	size := len(c.injectPropagators)
	if size == 0 {
		return nil
	} else if size == 1 {
		c.cachedInjector = c.injectPropagators[0]
	} else {
		c.cachedInjector = propagation.NewCompositeTextMapPropagator(c.injectPropagators...)
	}
	return c.cachedInjector
}

func (c *Config) AddInjector(p propagation.TextMapPropagator) {
	c.injectPropagators = append(c.injectPropagators, p)
	c.cachedInjector = nil
}

func (c *Config) DynamicInjector() func(*http.Request) propagation.TextMapPropagator {
	return c.dynamicInjector
}

func applyDefault(cfg *Config) {
	if cfg.linkExtractors == nil {
		cfg.linkExtractors = make([]SpanLinkExtract, 0, 4)
	}
	if cfg.withHeaders == nil {
		cfg.withHeaders = make([]string, 0, 4)
	}
	if cfg.propagators == nil {
		cfg.propagators = make([]propagation.TextMapPropagator, 0, 4)
	}
	if cfg.serverName == "" {
		if executable, err := os.Executable(); err == nil {
			cfg.serverName = filepath.Base(executable)
		}
	}
	if cfg.allowMethods == nil {
		cfg.allowMethods = map[string]bool{
			"GET":    true,
			"POST":   true,
			"PUT":    true,
			"DELETE": true,
			"PATCH":  true,
		}
	}
	if cfg.excludeUrls == nil {
		cfg.excludeUrls = make(map[string]bool, 4)
	}
}

type Option func(*Config)

func MakeTraceConfig(opts ...Option) *Config {
	cfg := Config{}
	applyDefault(&cfg)
	for _, option := range opts {
		option(&cfg)
	}
	return &cfg
}

func WithProvider(provider trace_sdk.IProvider) Option {
	return func(c *Config) {
		c.provider = provider
	}
}

// 使用trace propagator 决定如何从请求头中解析trace信息
func WithPropagators(propagators propagation.TextMapPropagator) Option {
	return func(c *Config) {
		if propagators != nil {
			c.AddPropagator(propagators)
		}
	}
}

// WithDefaultPropagator 使用opentelemetry默认协议解析trace信息
func WithDefaultPropagator() Option {
	return WithPropagators(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
}

// 使用jaeger协议提取trace信息
func WithJaegerPropagator(jaegerHeaderName string) Option {
	extractor := jaegerExtractor{headerName: jaegerHeaderName}
	propagator := MakeExtractPropagator(&extractor, jaegerHeaderName)
	return WithPropagators(propagator)
}

// 使用zipkin协议提取trace信息
func WithZipkinPropagator(zipkinHeaderName string) Option {
	extractor := zipkinExtractor{headerName: zipkinHeaderName}
	propagator := MakeExtractPropagator(&extractor, zipkinHeaderName)
	return WithPropagators(propagator)
}

// 使用opencensus协议提取trace信息
func WithOpencensusPropagator(headerName string) Option {
	extractor := opencensusExtractor{headerName: headerName}
	propagator := MakeExtractPropagator(&extractor, headerName)
	return WithPropagators(propagator)
}

// 设置服务名
func WithServerName(serverName string) Option {
	return func(c *Config) {
		c.serverName = serverName
	}
}

// 设置路由名
func WithRouteName(routeName string) Option {
	return func(c *Config) {
		c.routeName = routeName
	}
}

type SpanLinkExtract func(propagation.HeaderCarrier) *trace.Link

// 配置从请求头中解析关联trace信息，适用于将非propagator能解析到trace信息添加到link中
func WithLinksFromHeader(extractor SpanLinkExtract) Option {
	return func(c *Config) {
		c.linkExtractors = append(c.linkExtractors, extractor)
	}
}

func withLinkExtractor(extractor ISpanContextExtractor, instrumentType string) Option {
	linkExtractor := func(carrier propagation.HeaderCarrier) *trace.Link {
		sc := extractor.Extract(carrier)
		if sc != nil {
			return &trace.Link{SpanContext: *sc, Attributes: []attribute.KeyValue{attribute.String("instrument", instrumentType)}}
		}
		return nil
	}
	return func(c *Config) {
		c.linkExtractors = append(c.linkExtractors, linkExtractor)
	}
}

// 配置从请求头中按jaeger协议解析关联trace信息添加到link中
func WithJaegerLinksHeader(jaegerHeaderName string) Option {
	extractor := jaegerExtractor{headerName: jaegerHeaderName}
	return withLinkExtractor(&extractor, "jaeger")
}

// 配置从请求头中按zipkin协议解析关联trace信息添加到link中
func WithZipkinLinksHeader(zipkinHeaderName string) Option {
	extractor := zipkinExtractor{headerName: zipkinHeaderName}
	return withLinkExtractor(&extractor, "zipkin")
}

// 配置从请求头中按opencensus协议解析关联trace信息添加到link中
func WithOpenCensusLinksHeader(headName string) Option {
	extractor := opencensusExtractor{headerName: headName}
	return withLinkExtractor(&extractor, "opencensus")
}

func WithHeaderAttributes(headerKeys ...string) Option {
	return func(c *Config) {
		c.withHeaders = append(c.withHeaders, headerKeys...)
	}
}

// 配置从请求头中按Eagleeye协议解析关联trace信息添加到link中
func WithEagleeyeHeader(traceIdKey, rpcIdKey string) Option {
	return WithHeaderAttributes(traceIdKey, rpcIdKey)
}

func WithHeadRequest() Option {
	return func(c *Config) {
		c.allowMethods["HEAD"] = true
	}
}

func WithOptionsRequest() Option {
	return func(c *Config) {
		c.allowMethods["OPTIONS"] = true
	}
}

// 使用trace propagator 决定向请求头中插入trace信息
func WithInjectors(propagators propagation.TextMapPropagator) Option {
	return func(c *Config) {
		if propagators != nil {
			c.AddInjector(propagators)
		}
	}
}

// 使用opentelemetry默认的inject propagator
func WithDefaultInjector() Option {
	return WithInjectors(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
}

// 使用jaeger协议propagator
func WithJaegerInjector(headerKey string) Option {
	injector := inject.MakeJaegerInjector(headerKey)
	return WithInjectors(inject.MakeInjectPropagator(injector, headerKey))
}

// 使用zipkin协议propagator
func WithZipkinInjector(headerKey string) Option {
	injector := inject.MakeZipkinInjector(headerKey)
	return WithInjectors(inject.MakeInjectPropagator(injector, headerKey))
}

// 使用opencensus协议propagator
func WithOpencensusInjector(headerKey string) Option {
	injector := inject.MakeOpencensusInjector(headerKey)
	return WithInjectors(inject.MakeInjectPropagator(injector, headerKey))
}

// 根据请求信息决定使用何种propagator; 会优先使用该选项决定的propagator，如果提供的函数返回nil，则使用With{XXX}Propagator指定的固定的接口
func WithDynamicInjector(f func(*http.Request) propagation.TextMapPropagator) Option {
	return func(c *Config) {
		c.dynamicInjector = f
	}
}

// WithExcludeUrls 指定不应用trace的url
func WithExcludeUrls(urls ...string) Option {
	return func(c *Config) {
		for _, url := range urls {
			c.excludeUrls[url] = true
		}
	}
}
