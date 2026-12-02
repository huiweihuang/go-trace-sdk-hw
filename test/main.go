package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
	"go.opentelemetry.io/otel/trace"
)

func main() {
	trace_sdk.StartGlobal(trace_sdk.Config{
		ServiceNamespace: "demo_observability",
		ServiceName:      "trace_test",
		ServiceVersion:   "v0.1",
		Environment:      "dev",
		TraceOutput:      "stdout",
	})
	defer trace_sdk.ShutdownGlobal(context.Background())

	helloHandler := func(w http.ResponseWriter, req *http.Request) {
		ctx, span := trace_sdk.GlobalTracer().Start(
			req.Context(),
			req.Method+" "+req.RequestURI,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(semconv.NetAttributesFromHTTPRequest("tcp", req)...),
			trace.WithAttributes(semconv.EndUserAttributesFromHTTPRequest(req)...),
			trace.WithAttributes(semconv.HTTPServerAttributesFromHTTPRequest(req.RequestURI, "", req)...),
		)
		defer span.End()
		if time.Now().Unix()%10 == 0 {
			_, _ = io.WriteString(w, "Hello, world!\n")
		} else {
			// 如果您需要记录一些事件，可以获取Context中的Span并添加Event。
			span.AddEvent("say : Hello, I am david", trace.WithAttributes(attribute.KeyValue{
				Key:   "label-key-1",
				Value: attribute.StringValue("label-value-1"),
			}))
			doSomething(ctx)
			span.SetStatus(codes.Ok, codes.Ok.String())

			_, _ = io.WriteString(w, "Hello, I am david!\n")
		}
	}

	// 使用otel net/http的自动注入方式，只需要使用otelhttp.NewHandler包裹http.Handler即可。
	otelHandler := http.HandlerFunc(helloHandler)

	http.Handle("/hello", otelHandler)
	fmt.Println("Now listen port 8083, you can visit 127.0.0.1:8083/hello .")
	err := http.ListenAndServe(":8083", nil)
	if err != nil {
		panic(err)
	}
}

func doSomething(ctx context.Context) {
	_, span := trace_sdk.GlobalTracer().Start(ctx, "doSomething", trace.WithSpanKind(trace.SpanKindInternal))
	defer span.End()
	time.Sleep(100 * time.Millisecond)
}
