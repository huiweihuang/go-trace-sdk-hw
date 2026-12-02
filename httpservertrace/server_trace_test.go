package httpservertrace

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type traceWriter struct {
	name  string
	datas []map[string]interface{}
}

func (w *traceWriter) Write(p []byte) (n int, err error) {
	fmt.Print(w.name, "> ", string(p))
	obj := map[string]interface{}{}
	json.Unmarshal(p, &obj)
	w.datas = append(w.datas, obj)
	return len(p), nil
}

func opencensusHeader(traceId, spanIdStr string) string {
	spanId, _ := SpanIDFromString(spanIdStr)
	sid := binary.BigEndian.Uint64(spanId[:])
	header := fmt.Sprintf("%s/%d;o=%d", traceId, sid, 1)
	return header
}

func TestHttpServerTrace(t *testing.T) {
	r := httptest.NewRequest("GET", "/test", nil)
	r.Header.Add("Automath-Trace-Id", "22e607d808c382f6:22e607d808c382f6:0000000000000000:1")
	r.Header.Add("Eagleeye-Traceid", "73df201c16589187143491968e")
	r.Header.Add("Trace-Id", "82f89b61358ab3b1fab50166e7b781ad")
	r.Header.Add("Opencensus-Trace", opencensusHeader("32e607d808c382f6", "22e607d808c382f7"))
	r.Header.Add("Zipkin-Trace", "42e607d808c382f6-22e607d808c382f8-1")
	w := httptest.NewRecorder()
	ctx := context.Background()
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{0x01},
		SpanID:     trace.SpanID{0x01},
		TraceFlags: trace.TraceFlags(0x01),
	})
	ctx = trace.ContextWithRemoteSpanContext(ctx, sc)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 4), name: "p1"}
	w2 := traceWriter{datas: make([]map[string]interface{}, 0, 4), name: "w2"}
	trace_sdk.StartGlobal(trace_sdk.Config{TraceWriter: &w2})
	provider, _ := trace_sdk.Start(trace_sdk.Config{TraceWriter: &tWriter})
	ctx, rspan := provider.Tracer().Start(ctx, "test")
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(r.Header))
	// t.Errorf("rheader %v", r.Header)

	statusCode := 200
	http.DefaultServeMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("handler")
		span := trace.SpanFromContext(r.Context())
		fmt.Printf("traceID=%s spanID=%s\n", span.SpanContext().TraceID().String(), span.SpanContext().SpanID().String())
		if sc.TraceID().String() != span.SpanContext().TraceID().String() {
			t.Errorf("request trace id error: %s expect %s", span.SpanContext().TraceID().String(), sc.TraceID().String())
		}

		w.WriteHeader(statusCode)
		fmt.Fprint(w, "good")
	})

	gr := HandlerProxy(
		http.DefaultServeMux,
		WithProvider(provider),
		WithJaegerLinksHeader("Automath-Trace-Id"),
		WithEagleeyeHeader("Eagleeye-Traceid", "Rpcid"),
		WithHeaderAttributes("Trace-Id", "X-Forwarded-Host"),
		WithOpenCensusLinksHeader("Opencensus-Trace"),
		WithZipkinLinksHeader("Zipkin-Trace"),
		WithZipkinLinksHeader("Zipkin-Tracex"),
	)

	gr.ServeHTTP(w, r)
	rspan.End()
	provider.Shutdown(ctx)
	trace_sdk.ShutdownGlobal(ctx)

	if len(w2.datas) != 0 {
		t.Errorf("test fail. w2.datas must be empty")
	}
	if len(tWriter.datas) != 2 {
		t.Errorf("trace data error; len=%d expect %d", len(tWriter.datas), 2)
	} else {
		reqSpan := tWriter.datas[0]
		rootSpan := tWriter.datas[1]
		if rootSpan["parentSpanID"].(string) != sc.SpanID().String() {
			t.Errorf("test parent span id error: %s expect %s", rootSpan["parentSpanID"].(string), sc.SpanID().String())
		}
		if reqSpan["parentSpanID"].(string) != rootSpan["spanID"].(string) {
			t.Errorf("test parent span id error: %s expect %s", reqSpan["parentSpanID"].(string), rootSpan["spanID"].(string))
		}
		reqAttr := reqSpan["attribute"].(map[string]interface{})
		if fmt.Sprintf("%v", reqAttr["http.status_code"]) != fmt.Sprintf("%d", statusCode) {
			t.Errorf("request span http.status_code err. %v", reqSpan)
		}

		checkMapKey(t, "header check", reqAttr, map[string]interface{}{
			"header.Eagleeye-Traceid": "73df201c16589187143491968e",
			"header.Trace-Id":         "82f89b61358ab3b1fab50166e7b781ad",
		})

		links := reqSpan["links"].([]interface{})
		if len(links) != 3 {
			t.Errorf("links count err %d expect 3", len(links))
		} else {
			checkMapKey(t, "jaeger link check", links[0].(map[string]interface{}), map[string]interface{}{
				"traceID": "000000000000000022e607d808c382f6",
				"spanID":  "22e607d808c382f6",
			})
			checkMapKey(t, "opencensus link check", links[1].(map[string]interface{}), map[string]interface{}{
				"traceID": "000000000000000032e607d808c382f6",
				"spanID":  "22e607d808c382f7",
			})
			checkMapKey(t, "zipkin link check", links[2].(map[string]interface{}), map[string]interface{}{
				"traceID": "000000000000000042e607d808c382f6",
				"spanID":  "22e607d808c382f8",
			})
		}
	}
}

func checkMapKey(t *testing.T, name string, m map[string]interface{}, expects map[string]interface{}) {
	for k, expectValue := range expects {
		v, has := m[k]
		if !has {
			t.Errorf("%s not contains key: %s expect %v", name, k, expectValue)
		} else if v != expectValue {
			t.Errorf("%s not expect key=%s value %v expect %v", name, k, v, expectValue)
		}
	}
}

func TestJaegerExtractPropagator(t *testing.T) {
	r := httptest.NewRequest("GET", "/test", nil)
	r.Header.Add("Automath-Trace-Id", "22e607d808c382f6:22e607d808c382f6:0000000000000000:1")
	r.Header.Add("Eagleeye-Traceid", "73df201c16589187143491968e")
	r.Header.Add("Trace-Id", "82f89b61358ab3b1fab50166e7b781ad")
	r.Header.Add("Opencensus-Trace", opencensusHeader("32e607d808c382f6", "22e607d808c382f7"))
	r.Header.Add("Zipkin-Trace", "42e607d808c382f6-22e607d808c382f8-1")
	w := httptest.NewRecorder()
	ctx := context.Background()

	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 4)}
	provider, _ := trace_sdk.Start(trace_sdk.Config{TraceWriter: &tWriter})

	gr := HandlerProxy(
		http.DefaultServeMux,
		WithProvider(provider),
		WithJaegerPropagator("Automath-Trace-Id"),
		WithEagleeyeHeader("Eagleeye-Traceid", "Rpcid"),
		WithHeaderAttributes("Trace-Id", "X-Forwarded-Host"),
		WithOpenCensusLinksHeader("Opencensus-Trace"),
		WithZipkinLinksHeader("Zipkin-Trace"),
		WithZipkinLinksHeader("Zipkin-Tracex"),
	)

	gr.ServeHTTP(w, r)
	provider.Shutdown(ctx)

	if len(tWriter.datas) != 1 {
		t.Errorf("trace data error; len=%d expect %d", len(tWriter.datas), 1)
	} else {
		reqSpan := tWriter.datas[0]
		if reqSpan["parentSpanID"].(string) != "22e607d808c382f6" {
			t.Errorf("test parent span id error: %s expect %s", reqSpan["parentSpanID"].(string), "22e607d808c382f6")
		}
		if reqSpan["traceID"].(string) != "000000000000000022e607d808c382f6" {
			t.Errorf("test trace id error: %s expect %s", reqSpan["traceID"].(string), "000000000000000022e607d808c382f6")
		}
	}
}

func TestZipkinExtractPropagator(t *testing.T) {
	r := httptest.NewRequest("GET", "/test", nil)
	r.Header.Add("Automath-Trace-Id", "22e607d808c382f6:22e607d808c382f6:0000000000000000:1")
	r.Header.Add("Eagleeye-Traceid", "73df201c16589187143491968e")
	r.Header.Add("Trace-Id", "82f89b61358ab3b1fab50166e7b781ad")
	r.Header.Add("Opencensus-Trace", opencensusHeader("32e607d808c382f6", "22e607d808c382f7"))
	r.Header.Add("Zipkin-Trace", "42e607d808c382f6-22e607d808c382f8-1")
	w := httptest.NewRecorder()
	ctx := context.Background()

	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 4)}
	provider, _ := trace_sdk.Start(trace_sdk.Config{TraceWriter: &tWriter})

	gr := HandlerProxy(
		http.DefaultServeMux,
		WithProvider(provider),
		WithJaegerPropagator("Automath-Trace-Id"),
		WithZipkinPropagator("Zipkin-Trace"),
		WithEagleeyeHeader("Eagleeye-Traceid", "Rpcid"),
		WithHeaderAttributes("Trace-Id", "X-Forwarded-Host"),
		WithOpenCensusLinksHeader("Opencensus-Trace"),
		WithZipkinLinksHeader("Zipkin-Trace"),
		WithZipkinLinksHeader("Zipkin-Tracex"),
	)

	gr.ServeHTTP(w, r)
	provider.Shutdown(ctx)

	if len(tWriter.datas) != 1 {
		t.Errorf("trace data error; len=%d expect %d", len(tWriter.datas), 1)
	} else {
		reqSpan := tWriter.datas[0]
		if reqSpan["parentSpanID"].(string) != "22e607d808c382f8" {
			t.Errorf("test parent span id error: %s expect %s", reqSpan["parentSpanID"].(string), "22e607d808c382f8")
		}
		if reqSpan["traceID"].(string) != "000000000000000042e607d808c382f6" {
			t.Errorf("test trace id error: %s expect %s", reqSpan["traceID"].(string), "000000000000000042e607d808c382f6")
		}
	}
}

func TestOpencensusExtractPropagator(t *testing.T) {
	r := httptest.NewRequest("GET", "/test", nil)
	r.Header.Add("Automath-Trace-Id", "22e607d808c382f6:22e607d808c382f6:0000000000000000:1")
	r.Header.Add("Eagleeye-Traceid", "73df201c16589187143491968e")
	r.Header.Add("Trace-Id", "82f89b61358ab3b1fab50166e7b781ad")
	r.Header.Add("Opencensus-Trace", opencensusHeader("32e607d808c382f6", "22e607d808c382f7"))
	r.Header.Add("Zipkin-Trace", "42e607d808c382f6-22e607d808c382f8-1")
	w := httptest.NewRecorder()
	ctx := context.Background()

	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 4)}
	trace_sdk.StartGlobal(trace_sdk.Config{TraceWriter: &tWriter})

	gr := HandlerProxy(
		http.DefaultServeMux,
		WithJaegerPropagator("Automath-Trace-Id"),
		WithZipkinPropagator("Zipkin-Trace"),
		WithOpencensusPropagator("Opencensus-Trace"),
		WithEagleeyeHeader("Eagleeye-Traceid", "Rpcid"),
		WithHeaderAttributes("Trace-Id", "X-Forwarded-Host"),
		WithOpenCensusLinksHeader("Opencensus-Trace"),
		WithZipkinLinksHeader("Zipkin-Trace"),
		WithZipkinLinksHeader("Zipkin-Tracex"),
	)

	gr.ServeHTTP(w, r)
	trace_sdk.ShutdownGlobal(ctx)

	if len(tWriter.datas) != 1 {
		t.Errorf("trace data error; len=%d expect %d", len(tWriter.datas), 1)
	} else {
		reqSpan := tWriter.datas[0]
		if reqSpan["parentSpanID"].(string) != "22e607d808c382f7" {
			t.Errorf("test parent span id error: %s expect %s", reqSpan["parentSpanID"].(string), "22e607d808c382f7")
		}
		if reqSpan["traceID"].(string) != "000000000000000032e607d808c382f6" {
			t.Errorf("test trace id error: %s expect %s", reqSpan["traceID"].(string), "000000000000000032e607d808c382f6")
		}
	}
}

func TestInjector(t *testing.T) {
	r := httptest.NewRequest("GET", "/test", nil)
	r.Header.Add("Automath-Trace-Id", "22e607d808c382f6:22e607d808c382f6:0000000000000000:1")
	w := httptest.NewRecorder()
	ctx := context.Background()

	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 4)}
	trace_sdk.StartGlobal(trace_sdk.Config{TraceWriter: &tWriter})

	hf := HandleFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.Header.Get("Traceparent"), "00-000000000000000022e607d808c382f6-") {
				t.Errorf("test injector fail. header wrong %s expect prefix %s", r.Header.Get("Traceparent"), "00-000000000000000022e607d808c382f6-")
			}
		},
		WithJaegerPropagator("Automath-Trace-Id"),
		WithDefaultInjector(),
	)
	hf(w, r)

	trace_sdk.ShutdownGlobal(ctx)
	if len(tWriter.datas) != 1 {
		t.Errorf("test inject fail. trace size=%d expect %d", len(tWriter.datas), 1)
	} else {
		info := tWriter.datas[0]
		if info["traceID"].(string) != "000000000000000022e607d808c382f6" || info["parentSpanID"].(string) != "22e607d808c382f6" {
			t.Errorf("test inject fail. %s expect traceID=%s parentSpanID=%s", info, "000000000000000022e607d808c382f6", "22e607d808c382f6")
		}
	}
}

func TestExcludeUrl(t *testing.T) {
	r := httptest.NewRequest("GET", "/test?x=1", nil)
	w := httptest.NewRecorder()
	ctx := context.Background()
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{0x01},
		SpanID:     trace.SpanID{0x01},
		TraceFlags: trace.TraceFlags(0x01),
	})
	ctx = trace.ContextWithRemoteSpanContext(ctx, sc)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 4), name: "p1"}
	w2 := traceWriter{datas: make([]map[string]interface{}, 0, 4), name: "w2"}
	trace_sdk.StartGlobal(trace_sdk.Config{TraceWriter: &w2})
	provider, _ := trace_sdk.Start(trace_sdk.Config{TraceWriter: &tWriter})
	ctx, rspan := provider.Tracer().Start(ctx, "test")
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(r.Header))

	statusCode := 200
	http.DefaultServeMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("handler")
		span := trace.SpanFromContext(r.Context())
		if span.SpanContext().IsValid() {
			t.Errorf("trace must be empty. but traceID=%s spanID=%s\n", span.SpanContext().TraceID().String(), span.SpanContext().SpanID().String())
		}

		w.WriteHeader(statusCode)
		fmt.Fprint(w, "good")
	})

	gr := HandlerProxy(
		http.DefaultServeMux,
		WithProvider(provider),
		WithExcludeUrls("/test", "/xx"),
	)

	gr.ServeHTTP(w, r)
	rspan.End()
	provider.Shutdown(ctx)
	trace_sdk.ShutdownGlobal(ctx)
}
