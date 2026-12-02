package roundtriptrace

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-resty/resty/v2"
	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"github.com/huiweihuang/go-trace-sdk-hw/inject"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func TestResty(t *testing.T) {
	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 8)}
	trace_sdk.StartGlobal(trace_sdk.Config{TraceWriter: &tWriter})
	ctx, rspan := trace_sdk.GlobalTracer().Start(context.Background(), "test")
	propagator := propagation.TraceContext{}
	testCtx := context.TODO()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.WriteHeader(http.StatusOK)
			testCtx = propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
			fmt.Fprintln(w, `ok`)
			return
		default:
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}))
	defer ts.Close()

	refClient := resty.New()
	refClient.GetClient().Transport = TraceTransportProxy(refClient.GetClient().Transport, WithPropagator(propagator))
	rc := resty.NewWithClient(refClient.GetClient())
	res, err := rc.R().SetContext(ctx).Get(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	if want, have := http.StatusOK, res.StatusCode(); want != have {
		t.Fatalf("want Status=%d, have %d", want, have)
	}
	rspan.End()
	trace_sdk.ShutdownGlobal(context.Background())

	subSpanCount := 1
	if len(tWriter.datas) != subSpanCount+1 {
		b, _ := json.Marshal(tWriter.datas)
		t.Errorf("span count err. %d expect %d\n%s", len(tWriter.datas), subSpanCount+1, string(b))
	} else {
		injectSpan := trace.SpanFromContext(testCtx)
		for i := 0; i < subSpanCount; i++ {
			s := tWriter.datas[i]
			tid := s["traceID"].(string)
			pid := s["parentSpanID"].(string)
			if tid != rspan.SpanContext().TraceID().String() {
				b, _ := json.Marshal(s)
				t.Errorf("span trace id err. %s expect %s\n%s", tid, rspan.SpanContext().TraceID().String(), string(b))
			}
			if pid != rspan.SpanContext().SpanID().String() {
				b, _ := json.Marshal(s)
				t.Errorf("span parent id err. %s expect %s\n%s", pid, rspan.SpanContext().SpanID().String(), string(b))
			}

			if tid != injectSpan.SpanContext().TraceID().String() {
				b, _ := json.Marshal(s)
				t.Errorf("inject span trace id err. %s expect %s\n%s", tid, injectSpan.SpanContext().TraceID().String(), string(b))
			}
			if s["spanID"].(string) != injectSpan.SpanContext().SpanID().String() {
				b, _ := json.Marshal(s)
				t.Errorf("inject span id err. %s expect %s\n%s", s["spanID"].(string), injectSpan.SpanContext().SpanID().String(), string(b))
			}
		}
	}
}

func TestInjectHeader(t *testing.T) {
	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 8)}
	provider, _ := trace_sdk.Start(trace_sdk.Config{TraceWriter: &tWriter})
	rspan := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{0x01},
		SpanID:     trace.SpanID{0x01},
		TraceFlags: trace.TraceFlags(0x01),
	})
	ctx := trace.ContextWithSpanContext(context.Background(), rspan)

	headers := map[string]string{
		"jaegerHeader": "01000000000000000000000000000000:",
		"zipkinHeader": "01000000000000000000000000000000-",
		"openHeader":   "01000000000000000000000000000000/",
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.WriteHeader(http.StatusOK)
			for k, prefix := range headers {
				if !strings.HasPrefix(r.Header.Get(k), prefix) {
					t.Errorf("test inject header %s fail. %s expect prefix %s", k, r.Header.Get(k), prefix)
				}
			}
			fmt.Fprintln(w, `ok`)
			return
		default:
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}))
	defer ts.Close()

	refClient := resty.New()
	refClient.GetClient().Transport = TraceTransportProxy(
		refClient.GetClient().Transport,
		WithProvider(provider),
		WithJaegerPropagator("jaegerHeader"),
		WithZipkinPropagator("zipkinHeader"),
		WithOpencensusPropagator("openHeader"),
	)
	rc := resty.NewWithClient(refClient.GetClient())
	res, err := rc.R().SetContext(ctx).Get(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	if want, have := http.StatusOK, res.StatusCode(); want != have {
		t.Fatalf("want Status=%d, have %d", want, have)
	}
	provider.Shutdown(context.Background())
}

func TestDynamicInjectHeader(t *testing.T) {
	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 8)}
	provider, _ := trace_sdk.Start(trace_sdk.Config{TraceWriter: &tWriter})
	rspan := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{0x01},
		SpanID:     trace.SpanID{0x01},
		TraceFlags: trace.TraceFlags(0x01),
	})
	ctx := trace.ContextWithSpanContext(context.Background(), rspan)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			prefix := "01000000000000000000000000000000:"
			k := "jaegerHeader"
			if !strings.HasPrefix(r.Header.Get(k), prefix) {
				t.Errorf("test dynamic inject header %s fail. %s expect prefix %s", k, r.Header.Get(k), prefix)
			}
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, `ok`)
			return
		case "/zipkin":
			prefix := "01000000000000000000000000000000-"
			k := "zipkinHead"
			if !strings.HasPrefix(r.Header.Get(k), prefix) {
				t.Errorf("test dynamic inject header %s fail. %s expect prefix %s", k, r.Header.Get(k), prefix)
			}
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, `ok`)
		default:
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}))
	defer ts.Close()

	refClient := resty.New()
	refClient.GetClient().Transport = TraceTransportProxy(
		refClient.GetClient().Transport,
		WithProvider(provider),
		WithDynamicPropagator(func(r *http.Request) propagation.TextMapPropagator {
			if r.URL.Path == "/zipkin" {
				injector := inject.MakeZipkinInjector("zipkinHead")
				return inject.MakeInjectPropagator(injector)
			}
			return nil
		}),
		WithJaegerPropagator("jaegerHeader"),
	)
	{
		rc := resty.NewWithClient(refClient.GetClient())
		res, err := rc.R().SetContext(ctx).Get(ts.URL)
		if err != nil {
			t.Fatal(err)
		}
		if want, have := http.StatusOK, res.StatusCode(); want != have {
			t.Fatalf("want Status=%d, have %d", want, have)
		}
	}
	{
		rc := resty.NewWithClient(refClient.GetClient())
		res, err := rc.R().SetContext(ctx).Get(ts.URL + "/zipkin")
		if err != nil {
			t.Fatal(err)
		}
		if want, have := http.StatusOK, res.StatusCode(); want != have {
			t.Fatalf("want Status=%d, have %d", want, have)
		}
	}
	provider.Shutdown(context.Background())
}
