package gormtrace

import (
	"context"
	"encoding/json"
	"testing"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type testModel struct {
	gorm.Model
	Name string
}

type traceWriter struct {
	datas []map[string]interface{}
}

func (w *traceWriter) Write(p []byte) (n int, err error) {
	obj := map[string]interface{}{}
	json.Unmarshal(p, &obj)
	w.datas = append(w.datas, obj)
	return len(p), nil
}

func TestGormTrace(t *testing.T) {
	tWriter := traceWriter{datas: make([]map[string]interface{}, 0, 8)}
	trace_sdk.StartGlobal(trace_sdk.Config{TraceWriter: &tWriter})

	ctx, rspan := trace_sdk.GlobalTracer().Start(context.Background(), "test")

	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		t.Error("open db err: ", err)
		return
	}
	db.Use(Plugin(WithDBSystem("sqllite"), WithDBName("test")))
	m := testModel{Name: "xx"}
	session := db.Session(&gorm.Session{DryRun: true}).WithContext(ctx)
	// 1. create
	session.Create(&m)
	// 2. query
	qm := testModel{}
	session.Model(&qm).First(&qm)
	// 3. update
	qm.ID = 1
	qm.Name = "yy"
	session.Save(&qm)
	// 4. row
	// session.Table("test_models").Where("id = ?", 1).Row()
	// 5. raw
	// session.Raw("select id, name from test_models where id= ?", 1).Scan(&m)
	// 6. delete
	qm.ID = 1
	session.Delete(&qm)
	rspan.End()
	trace_sdk.ShutdownGlobal(context.Background())

	if len(tWriter.datas) != 5 {
		t.Errorf("span count err. %d expect %d", len(tWriter.datas), 5)
	} else {
		for i := 0; i < 4; i++ {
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
