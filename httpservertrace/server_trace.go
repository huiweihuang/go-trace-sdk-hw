package httpservertrace

import (
	"io"
	"net/http"
	"strings"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
	"go.opentelemetry.io/otel/trace"
)

/**
 * HandlerProxy 代理原handler，实现trace解析&埋点
 * - 使用WithPropagators 指定如何解析上游trace信息
 * - 如上游携带了多份不同的trace信息（注：一般是上游留的坑），WithPropagators只能跟随一份trace，其余trace信息可用 With{XXX}LinksHeader 选项记录到links中，支持如下协议：
 *    - WithJaegerLinksHeader jaeger协议请求头
 *    - WithZipkinLinksHeader zipkin协议请求头
 *    - WithOpenCensusLinksHeader opencensus协议请求头
 * - 或不兼容上游trace协议(如：Eagleeye) 可用 WithHeaderAttributes 将trace信息记录到 attribute中
 */
func HandlerProxy(handler http.Handler, opts ...Option) http.Handler {
	tHandler := makeTraceHandler(opts...)
	tHandler.handle = handler.ServeHTTP
	return tHandler
}

/**
 * HandlerMiddleware 中间件模式实现trace解析&埋点
 * - 使用WithPropagators 指定如何解析上游trace信息
 * - 如上游携带了多份不同的trace信息（注：一般是上游留的坑），WithPropagators只能跟随一份trace，其余trace信息可用 With{XXX}LinksHeader 选项记录到links中，支持如下协议：
 *    - WithJaegerLinksHeader jaeger协议请求头
 *    - WithZipkinLinksHeader zipkin协议请求头
 *    - WithOpenCensusLinksHeader opencensus协议请求头
 * - 或不兼容上游trace协议(如：Eagleeye) 可用 WithHeaderAttributes 将trace信息记录到 attribute中
 */
func HandlerMiddleware(opts ...Option) HandlerMiddlewareFunc {
	tHandler := makeTraceHandler(opts...)
	return func(h http.Handler) http.Handler {
		tHandler.handle = h.ServeHTTP
		return tHandler
	}
}

/**
 * HandleFunc 代理原handle func，实现trace解析&埋点
 * - 使用WithPropagators 指定如何解析上游trace信息
 * - 如上游携带了多份不同的trace信息（注：一般是上游留的坑），WithPropagators只能跟随一份trace，其余trace信息可用 With{XXX}LinksHeader 选项记录到links中，支持如下协议：
 *    - WithJaegerLinksHeader jaeger协议请求头
 *    - WithZipkinLinksHeader zipkin协议请求头
 *    - WithOpenCensusLinksHeader opencensus协议请求头
 * - 或不兼容上游trace协议(如：Eagleeye) 可用 WithHeaderAttributes 将trace信息记录到 attribute中
 */
func HandleFunc(handle func(http.ResponseWriter, *http.Request), opts ...Option) func(http.ResponseWriter, *http.Request) {
	tHandler := makeTraceHandler(opts...)
	tHandler.handle = handle
	return tHandler.ServeHTTP
}

type HandlerMiddlewareFunc func(http.Handler) http.Handler

func makeTraceHandler(opts ...Option) *traceHandler {
	return &traceHandler{Config: MakeTraceConfig(opts...)}
}

func BuildSpanStartOptions(r *http.Request, cfg *Config) []trace.SpanStartOption {
	var links []trace.Link
	if len(cfg.linkExtractors) > 0 {
		links = make([]trace.Link, 0, len(cfg.linkExtractors))
		for _, extractor := range cfg.linkExtractors {
			link := extractor(propagation.HeaderCarrier(r.Header))
			if link != nil {
				links = append(links, *link)
			}
		}
	}

	var hKVs []attribute.KeyValue
	if len(cfg.withHeaders) > 0 {
		hKVs = make([]attribute.KeyValue, 0, len(cfg.withHeaders))
		for _, key := range cfg.withHeaders {
			h := r.Header.Get(key)
			if h != "" {
				hKVs = append(hKVs, attribute.String("header."+key, h))
			}
		}
	}

	opts := []trace.SpanStartOption{
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(semconv.NetAttributesFromHTTPRequest("tcp", r)...),
		trace.WithAttributes(semconv.EndUserAttributesFromHTTPRequest(r)...),
		trace.WithLinks(links...),
		trace.WithAttributes(hKVs...),
	}
	return opts
}

type traceHandler struct {
	handle func(http.ResponseWriter, *http.Request)
	*Config
}

func (h *traceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !h.ContainsAllowMethod(r.Method) || h.IsExcluedUrl(r.URL.Path) {
		h.handle(w, r)
		return
	}

	savedCtx := r.Context()
	ctx := h.Propagator().Extract(savedCtx, propagation.HeaderCarrier(r.Header))

	opts := BuildSpanStartOptions(r, h.Config)
	opts = append(opts, trace.WithAttributes(semconv.HTTPServerAttributesFromHTTPRequest(h.serverName, h.Config.routeName, r)...))

	spanAction := r.Method + " " + r.URL.Path
	var tracer trace.Tracer
	if h.provider != nil {
		tracer = h.provider.Tracer()
	} else {
		tracer = trace_sdk.GlobalTracer()
	}
	ctx, span := tracer.Start(ctx, spanAction, opts...)
	defer span.End()

	// serve the request to the next middleware
	writer := responseWriter{ResponseWriter: w}
	reqWapped := r.WithContext(ctx)
	var wBody bodyWrapper
	if r.Body != nil {
		wBody.ReadCloser = r.Body
		reqWapped.Body = &wBody
	}

	// 是否需要inject into header
	var injector propagation.TextMapPropagator
	if h.dynamicInjector != nil {
		injector = h.dynamicInjector(reqWapped)
	}
	if injector == nil {
		injector = h.Injector()
	}
	if injector != nil {
		injector.Inject(ctx, propagation.HeaderCarrier(reqWapped.Header))
	}

	h.handle(&writer, reqWapped)

	status := writer.Status()
	attrs := semconv.HTTPAttributesFromHTTPStatusCode(status)
	spanStatus, spanMessage := semconv.SpanStatusFromHTTPStatusCodeAndSpanKind(status, trace.SpanKindServer)
	span.SetAttributes(attrs...)
	span.SetStatus(spanStatus, spanMessage)
	writeErrStr := errorsToString(writer.errs)
	if writeErrStr != "" {
		span.SetAttributes(attribute.String("http.write_error", writeErrStr))
	}
	if wBody.err != nil && wBody.err != io.EOF {
		span.SetAttributes(attribute.String("http.read_error", wBody.err.Error()))
	}
	span.SetAttributes(
		attribute.Int64("http.read_bytes", wBody.read),
		attribute.Int("http.wrote_bytes", writer.size),
	)
}

func errorsToString(errs []error) string {
	if len(errs) == 0 {
		return ""
	}
	var buffer strings.Builder
	buffer.WriteString("[")
	for _, msg := range errs {
		if msg != io.EOF {
			buffer.WriteString(msg.Error() + "\t")
		}
	}
	if buffer.Len() > 0 {
		return "[" + buffer.String() + "]"
	}
	return ""
}
