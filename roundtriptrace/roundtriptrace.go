package roundtriptrace

import (
	"fmt"
	"net/http"
	"strings"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
	"go.opentelemetry.io/otel/trace"
)

// DefaultHttpClientWithTrace 创建实现trace埋点的默认HttpClient
func DefaultHttpClientWithTrace(opts ...Option) *http.Client {
	return &http.Client{
		Transport: TraceTransport(opts...),
	}
}

// TraceTransport 创建实现trace埋点的Transport
func TraceTransport(opts ...Option) http.RoundTripper {
	cfg := config{
		attributes: make([]attribute.KeyValue, 0, len(opts)),
		allowMethods: map[string]bool{
			"GET":    true,
			"POST":   true,
			"PUT":    true,
			"DELETE": true,
			"PATCH":  true,
		},
	}
	for _, option := range opts {
		option(&cfg)
	}
	return &traceTransport{
		config: cfg,
	}
}

// TraceTransportProxy 代理已有的Transport，实现trace埋点
func TraceTransportProxy(transport http.RoundTripper, opts ...Option) http.RoundTripper {
	options := make([]Option, 0, len(opts)+1)
	options = append(options, opts...)
	options = append(options, WithTransport(transport))
	return TraceTransport(options...)
}

type traceTransport struct {
	config
}

func (t *traceTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	methodUpper := strings.ToUpper(req.Method)
	if allow, ok := t.allowMethods[methodUpper]; !ok || !allow {
		return t.execute(req)
	}

	var tracer trace.Tracer
	if t.provider != nil {
		tracer = t.provider.Tracer()
	} else {
		tracer = trace_sdk.GlobalTracer()
	}
	arr := strings.SplitN(req.URL.String(), "?", 2)
	newCtx, span := tracer.Start(
		req.Context(),
		fmt.Sprintf("%s %s", req.Method, arr[0]),
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(t.attributes...),
		trace.WithAttributes(semconv.NetAttributesFromHTTPRequest("tcp", req)...),
		trace.WithAttributes(semconv.EndUserAttributesFromHTTPRequest(req)...),
		trace.WithAttributes(semconv.HTTPClientAttributesFromHTTPRequest(req)...),
	)
	defer span.End()

	var (
		res *http.Response
		err error
	)

	// inject trace header
	var propagator propagation.TextMapPropagator
	if t.dynamicPropagator != nil {
		propagator = t.dynamicPropagator(req)
	}
	if propagator == nil {
		propagator = t.Propagator()
	}
	if propagator != nil {
		propagator.Inject(newCtx, propagation.HeaderCarrier(req.Header))
	}

	res, err = t.execute(req)

	if res != nil {
		attrs := semconv.HTTPAttributesFromHTTPStatusCode(res.StatusCode)
		spanStatus, spanMessage := semconv.SpanStatusFromHTTPStatusCodeAndSpanKind(res.StatusCode, trace.SpanKindClient)
		span.SetAttributes(attrs...)
		span.SetStatus(spanStatus, spanMessage)
	}
	if err != nil {
		span.RecordError(err)
	}
	return res, err
}

func (t *traceTransport) execute(req *http.Request) (*http.Response, error) {
	if t.transport != nil {
		return t.transport.RoundTrip(req)
	} else {
		return http.DefaultTransport.RoundTrip(req)
	}
}
