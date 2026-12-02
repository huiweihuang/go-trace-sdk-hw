package inject

import (
	"context"
	"encoding/binary"
	"fmt"
	"strings"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type ISpanContextInjector interface {
	Inject(ctx context.Context, carrier propagation.TextMapCarrier)
}

func MakeDefaultInjector() ISpanContextInjector {
	return propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})
}

func MakeJaegerInjector(headerName string) ISpanContextInjector {
	return jaegerHeaderInjector{headerName: headerName}
}

func MakeZipkinInjector(headerName string) ISpanContextInjector {
	return zipkinHeaderInjector{headerName: headerName}
}

func MakeOpencensusInjector(headerName string) ISpanContextInjector {
	return opencensusHeaderInjector{headerName: headerName}
}

type jaegerHeaderInjector struct {
	headerName string
}

func (j jaegerHeaderInjector) Inject(ctx context.Context, carrier propagation.TextMapCarrier) {
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return
	}
	tStr := sc.TraceID().String()
	if strings.HasPrefix(tStr, "0000000000000000") {
		tStr = tStr[16:]
	}
	
	var flag int
	if sc.IsSampled() {
		flag = 1
	}
	scStr := fmt.Sprintf("%s:%s:%s:%x", tStr, sc.SpanID().String(), trace.SpanID{}.String(), flag)
	carrier.Set(j.headerName, scStr)
}


type zipkinHeaderInjector struct {
	headerName string
}

func (j zipkinHeaderInjector) Inject(ctx context.Context, carrier propagation.TextMapCarrier) {
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return
	}
	var header []string = make([]string, 0, 3)
	tStr := sc.TraceID().String()
	if strings.HasPrefix(tStr, "0000000000000000") {
		tStr = tStr[16:]
	}
	header = append(header, tStr, sc.SpanID().String())
	if sc.IsSampled() {
		header = append(header, "1")
	} else {
		header = append(header, "0")
	}

	scStr := strings.Join(header, "-")
	carrier.Set(j.headerName, scStr)
}


type opencensusHeaderInjector struct {
	headerName string
}

func (j opencensusHeaderInjector) Inject(ctx context.Context, carrier propagation.TextMapCarrier) {
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return
	}

	spanId := sc.SpanID()
	sid := binary.BigEndian.Uint64(spanId[:])
	var opt int = 0
	if sc.IsSampled() {
		opt = 1
	}
	header := fmt.Sprintf("%s/%d;o=%d", sc.TraceID().String(), sid, opt)
	carrier.Set(j.headerName, header)
}