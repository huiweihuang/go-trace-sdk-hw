package gintrace

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"net/http"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"github.com/huiweihuang/go-trace-sdk-hw/httpservertrace"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
	"go.opentelemetry.io/otel/trace"
)

/**
 * trace中间件;
 * opts信息参加 httpservertrace/server_trace.go HandlerProxy
 */
func Middleware(opts ...httpservertrace.Option) gin.HandlerFunc {
	cfg := httpservertrace.MakeTraceConfig(opts...)

	return func(c *gin.Context) {
		if !cfg.ContainsAllowMethod(c.Request.Method) || cfg.IsExcluedUrl(c.Request.URL.Path) {
			c.Next()
			return
		}

		savedCtx := c.Request.Context()
		defer func() {
			c.Request = c.Request.WithContext(savedCtx)
		}()
		ctx := cfg.Propagator().Extract(savedCtx, propagation.HeaderCarrier(c.Request.Header))

		opts := httpservertrace.BuildSpanStartOptions(c.Request, cfg)
		opts = append(opts, trace.WithAttributes(semconv.HTTPServerAttributesFromHTTPRequest(cfg.ServerName(), c.FullPath(), c.Request)...))

		spanAction := c.Request.Method + " "
		if c.FullPath() == "" {
			spanAction += c.Request.URL.Path
		} else {
			spanAction += c.FullPath()
		}
		var tracer trace.Tracer
		if cfg.Provider() != nil {
			tracer = cfg.Provider().Tracer()
		} else {
			tracer = trace_sdk.GlobalTracer()
		}
		ctx, span := tracer.Start(ctx, spanAction, opts...)
		defer span.End()

		// 是否需要inject into header
		var injector propagation.TextMapPropagator
		if cfg.DynamicInjector() != nil {
			injector = cfg.DynamicInjector()(c.Request)
		}
		if injector == nil {
			injector = cfg.Injector()
		}

		// pass the span through the request context
		c.Request = c.Request.WithContext(ctx)

		if injector != nil {
			injector.Inject(ctx, propagation.HeaderCarrier(c.Request.Header))
		}

		//request param
		if c.Request.Method == http.MethodGet {
			queryParams := c.Request.URL.Query()
			qp, _ := json.Marshal(queryParams)
			span.SetAttributes(attribute.String("http.query_param", string(qp)))
		} else {
			contentType := c.Request.Header.Get("Content-Type")
			if contentType == "application/json" {
				bodyBytes, _ := ioutil.ReadAll(c.Request.Body)
				c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
				span.SetAttributes(attribute.String("http.query_param", string(bodyBytes)))
			} else if contentType == "application/x-www-form-urlencoded" {
				c.Request.ParseForm()
				postParams := c.Request.PostForm
				b, _ := json.Marshal(postParams)
				span.SetAttributes(attribute.String("http.query_param", string(b)))
			}
		}

		// response data
		// 创建一个 bytes.Buffer 作为缓冲区
		buf := bytes.NewBuffer(nil)
		// 包装原始的 ResponseWriter
		orgWriter := c.Writer
		c.Writer = &responseWriterWrapper{ResponseWriter: orgWriter, Body: buf}

		// serve the request to the next middleware
		c.Next()

		// 恢复原始的 ResponseWriter
		c.Writer = orgWriter
		span.SetAttributes(attribute.String("http.response_data", buf.String()))

		status := c.Writer.Status()
		attrs := semconv.HTTPAttributesFromHTTPStatusCode(status)
		spanStatus, spanMessage := semconv.SpanStatusFromHTTPStatusCodeAndSpanKind(status, trace.SpanKindServer)
		span.SetAttributes(attrs...)
		span.SetStatus(spanStatus, spanMessage)
		span.SetAttributes(attribute.Int("http.wrote_bytes", c.Writer.Size()))
		if len(c.Errors) > 0 {
			span.SetAttributes(attribute.String("gin.errors", c.Errors.String()))
		}
	}
}

// responseWriterWrapper 是一个包装原始 ResponseWriter 的结构体，用于暂存响应消息
type responseWriterWrapper struct {
	gin.ResponseWriter
	Body *bytes.Buffer
}

// Write 重写 Write 方法，将响应内容写入 Body
func (w *responseWriterWrapper) Write(b []byte) (int, error) {
	w.Body.Write(b)
	return w.ResponseWriter.Write(b)
}
