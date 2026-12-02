package trace_sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

type traceWriter struct {
	name string
	datas []map[string]interface{}
}

func (w *traceWriter) Write(p []byte) (n int, err error) {
	fmt.Print(w.name, "> ", string(p))
	obj := map[string]interface{}{}
	json.Unmarshal(p, &obj)
	w.datas = append(w.datas, obj)
	return len(p), nil
}

func TestStart(t *testing.T) {
	w1 := traceWriter{datas: make([]map[string]interface{}, 0, 4), name: "w1"}
	p1, e1 := Start(Config{
		ServiceNamespace: "alv",
		ServiceName: "test",
		TraceWriter: &w1,
	})
	if e1 != nil {
		t.Fatal(e1)
	}

	w2 := traceWriter{datas: make([]map[string]interface{}, 0, 4), name: "w2"}
	p2, e2 := Start(Config{
		ServiceNamespace: "alv",
		ServiceName: "test2",
		TraceWriter: &w2,
	})
	if e2 != nil {
		t.Fatal(e2)
	}

	_, s1 := p1.Tracer().Start(context.TODO(), "action1")
	_, s2 := p2.Tracer().Start(context.Background(), "action2")
	s1.End()
	p1.Shutdown(context.Background())

	s2.End()
	p2.Shutdown(context.Background())

	if len(w1.datas) != 1 {
		t.Errorf("test fail. w1 trace count = %d expect %d", len(w1.datas), 1)
	} else {
		sinfo := w1.datas[0]
		if sinfo["traceID"].(string) != s1.SpanContext().TraceID().String() || 
			sinfo["spanID"].(string) != s1.SpanContext().SpanID().String() || 
			sinfo["name"] != "action1" {
			t.Errorf("test fail. w2 trace info = %v expect traceID=%s spanID=%s action=%s", sinfo, s1.SpanContext().TraceID().String(), s1.SpanContext().SpanID().String(), "action1")
		}
	}

	if len(w2.datas) != 1 {
		t.Errorf("test fail. w2 trace count = %d expect %d", len(w2.datas), 1)
	} else {
		sinfo := w2.datas[0]
		if sinfo["traceID"].(string) != s2.SpanContext().TraceID().String() || 
			sinfo["spanID"].(string) != s2.SpanContext().SpanID().String() || 
			sinfo["name"] != "action2" {
			t.Errorf("test fail. w2 trace info = %v expect traceID=%s spanID=%s action=%s", sinfo, s2.SpanContext().TraceID().String(), s2.SpanContext().SpanID().String(), "action2")
		}
	}
}

func TestGlobal(t *testing.T) {
	w1 := traceWriter{datas: make([]map[string]interface{}, 0, 4), name: "w1"}
	e1 := StartGlobal(Config{
		ServiceNamespace: "alv",
		ServiceName: "test",
		TraceWriter: &w1,
	})
	if e1 != nil {
		t.Fatal(e1)
	}

	_, s1 := GlobalTracer().Start(context.TODO(), "action1")
	s1.End()
	ShutdownGlobal(context.Background())

	if len(w1.datas) != 1 {
		t.Errorf("test fail. w1 trace count = %d expect %d", len(w1.datas), 1)
	} else {
		sinfo := w1.datas[0]
		if sinfo["traceID"].(string) != s1.SpanContext().TraceID().String() || 
			sinfo["spanID"].(string) != s1.SpanContext().SpanID().String() || 
			sinfo["name"] != "action1" {
			t.Errorf("test fail. w2 trace info = %v expect traceID=%s spanID=%s action=%s", sinfo, s1.SpanContext().TraceID().String(), s1.SpanContext().SpanID().String(), "action1")
		}
	}
}