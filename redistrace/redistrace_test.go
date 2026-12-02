package redistrace

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
)

type traceWriter struct {
	datas []map[string]interface{}
}

func (w *traceWriter) Write(p []byte) (n int, err error) {
	obj := map[string]interface{}{}
	json.Unmarshal(p, &obj)
	w.datas = append(w.datas, obj)
	return len(p), nil
}

func TestRedisTrace(t *testing.T) {
	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 8)}
	provider, _ := trace_sdk.Start(trace_sdk.Config{TraceWriter: &tWriter})

	ctx, rspan := provider.Tracer().Start(context.Background(), "test")

	rClient := redis.NewClient(&redis.Options{
		Addr:         "localhost:6379",
		Password:     "",
		DB:           0,
		DialTimeout:  3 * time.Millisecond,
		ReadTimeout:  3 * time.Millisecond,
		WriteTimeout: 3 * time.Millisecond,
	})
	rClient.AddHook(
		Hook(
			WithProvider(provider),
			WithDatabase(0),
		))
	session := rClient.WithContext(ctx)
	session.Get(ctx, "xxxx")
	session.Set(ctx, "yyy", 33, redis.KeepTTL)
	session.Pipelined(ctx, func(p redis.Pipeliner) error {
		p.Get(ctx, "aaa")
		p.Incr(ctx, "bbb")
		return nil
	})
	rspan.End()
	provider.Shutdown(context.Background())

	subSpanCount := 3
	if len(tWriter.datas) != subSpanCount+1 {
		b, _ := json.Marshal(tWriter.datas)
		t.Errorf("span count err. %d expect %d\n%s", len(tWriter.datas), subSpanCount+1, string(b))
	} else {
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
		}
	}
}
