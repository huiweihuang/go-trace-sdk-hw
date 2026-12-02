package roundtriptrace

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"github.com/olivere/elastic/v6"
)

type traceWriter struct {
	datas []map[string]interface{}
}

func (w *traceWriter) Write(p []byte) (n int, err error) {
	fmt.Print(string(p))
	obj := map[string]interface{}{}
	json.Unmarshal(p, &obj)
	w.datas = append(w.datas, obj)
	return len(p), nil
}

func TestElasticsearch(t *testing.T) {
	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 8)}
	trace_sdk.StartGlobal(trace_sdk.Config{TraceWriter: &tWriter})
	ctx, rspan := trace_sdk.GlobalTracer().Start(context.Background(), "test")

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, `{
				"name" : "Qg28M36",
				"cluster_name" : "docker-cluster",
				"cluster_uuid" : "rwHa7BBnRC2h8KoDfCbmuQ",
				"version" : {
					"number" : "6.3.2",
					"build_flavor" : "oss",
					"build_type" : "tar",
					"build_hash" : "053779d",
					"build_date" : "2018-07-20T05:20:23.451332Z",
					"build_snapshot" : false,
					"lucene_version" : "7.3.1",
					"minimum_wire_compatibility_version" : "5.6.0",
					"minimum_index_compatibility_version" : "5.0.0"
				},
				"tagline" : "You Know, for Search"
			}`)
			return
		default:
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}))
	defer ts.Close()

	client, err := elastic.NewClient(
		elastic.SetURL(ts.URL),
		elastic.SetHttpClient(DefaultHttpClientWithTrace(WithDBSystem("elasticsearch"))),
		elastic.SetHealthcheck(false),
		elastic.SetSniff(false),
	)
	if err != nil {
		t.Fatal(err)
	}
	res, code, err := client.Ping(ts.URL).Do(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if want, have := http.StatusOK, code; want != have {
		t.Fatalf("want Status=%d, have %d", want, have)
	}
	if want, have := "You Know, for Search", res.TagLine; want != have {
		t.Fatalf("want TagLine=%q, have %q", want, have)
	}
	rspan.End()
	trace_sdk.ShutdownGlobal(context.Background())

	subSpanCount := 1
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
