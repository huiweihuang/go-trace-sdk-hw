package exporter

import (
	"github.com/go-redis/redis/v8"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
)

const (
	maxEventsPerSpan = 128
)

type SpanStub struct {
	Name          string                 `json:"name"`
	OtlpName      string                 `json:"otlp.name"`
	OtlpVersion   string                 `json:"otlp.version"`
	Service       string                 `json:"service"`
	Host          string                 `json:"host"`
	Resource      map[string]interface{} `json:"resource"`
	Kind          int                    `json:"kind"`
	TraceID       string                 `json:"traceID"`
	SpanID        string                 `json:"spanID"`
	ParentSpanID  string                 `json:"parentSpanID"`
	StartTimeUnix uint64                 `json:"start"`
	EndTimeUnix   uint64                 `json:"end"`
	Duration      uint64                 `json:"duration"`
	StatusCode    string                 `json:"statusCode"`
	StatusMessage string                 `json:"statusMessage"`
	TraceState    string                 `json:"traceState"`
	Attribute     map[string]interface{} `json:"attribute"`
	Events        []*SpanEvent           `json:"logs"`
	Links         []*SpanLink            `json:"links"`
	XClientip     string                 `json:"x_clientip"`
	WroteBytes    int64                  `json:"wrote_bytes"`
	ReadBytes     int64                  `json:"read_bytes"`
}

type SpanEvent struct {
	Name          string                 `json:"name"`
	Attribute     map[string]interface{} `json:"attribute"`
	TimeUnixMilli uint64                 `json:"time"`
}

type SpanLink struct {
	TraceID    string                 `json:"traceID"`
	SpanID     string                 `json:"spanID"`
	TraceState string                 `json:"traceState"`
	Attribute  map[string]interface{} `json:"attribute"`
}

func SpanStubsFromReadOnlySpans(spans []trace.ReadOnlySpan, timestampNanoDivide int64) []interface{} {
	if len(spans) == 0 {
		return nil
	}
	stubs := make([]interface{}, 0, len(spans))
	for _, s := range spans {
		stub := SpanStubFromReadOnlySpan(s, timestampNanoDivide)
		//屏蔽status_code 308的日志
		if _, ok := stub.Attribute["http.status_code"]; ok {
			if stub.Attribute["http.status_code"].(int64) == 308 {
				continue
			}
		}
		stubs = append(stubs, SpanStubFromReadOnlySpan(s, timestampNanoDivide))
	}
	return stubs
}

func SpanStubFromReadOnlySpan(span trace.ReadOnlySpan, timestampNanoDivide int64) SpanStub {
	if span == nil {
		return SpanStub{}
	}
	if timestampNanoDivide == 0 {
		timestampNanoDivide = 1
	}
	attr := keyValues(span.Attributes())
	stub := SpanStub{
		Name:          span.Name(),
		Kind:          int(span.SpanKind()),
		TraceID:       span.SpanContext().TraceID().String(),
		SpanID:        span.SpanContext().SpanID().String(),
		TraceState:    span.SpanContext().TraceState().String(),
		StartTimeUnix: uint64(span.StartTime().UnixNano() / timestampNanoDivide),
		EndTimeUnix:   uint64(span.EndTime().UnixNano() / timestampNanoDivide),
		StatusCode:    span.Status().Code.String(),
		StatusMessage: span.Status().Description,
		Attribute:     attr,
	}

	if ipAddr, ok := attr["net.peer.ip"]; ok && ipAddr != nil {
		stub.XClientip = ipAddr.(string)
	}
	if wb, ok := attr["http.wrote_bytes"]; ok && wb != nil {
		stub.WroteBytes = wb.(int64)
	}

	if span.Parent().IsValid() {
		stub.ParentSpanID = span.Parent().SpanID().String()
	}
	stub.Duration = stub.EndTimeUnix - stub.StartTimeUnix
	if span.Resource() != nil {
		stub.Resource = keyValues(span.Resource().Attributes())
		getStringValueOrEmpty := func(k string) string {
			if v, ok := stub.Resource[k]; ok {
				return v.(string)
			}
			return ""
		}
		stub.Service = getStringValueOrEmpty(string(semconv.ServiceNameKey))
		stub.Host = getStringValueOrEmpty(string(semconv.HostNameKey))
		stub.OtlpName = getStringValueOrEmpty("otlp.name")
		stub.OtlpVersion = getStringValueOrEmpty("otlp.version")
	}
	stub.Events = spanEvents(span.Events())
	if len(stub.Events) > 0 {
		for _, v := range stub.Events {
			if val, ok := v.Attribute["exception.message"]; ok {
				if val == redis.Nil.Error() {
					return SpanStub{}
				}
			}
		}
	}
	stub.Links = links(span.Links())
	return stub
}

func keyValues(attrs []attribute.KeyValue) map[string]interface{} {
	if len(attrs) == 0 {
		return nil
	}
	obj := make(map[string]interface{}, len(attrs))
	for _, kv := range attrs {
		obj[string(kv.Key)] = kv.Value.AsInterface()
	}
	return obj
}

func spanEvents(es []trace.Event) []*SpanEvent {
	if len(es) == 0 {
		return nil
	}

	evCount := len(es)
	if evCount > maxEventsPerSpan {
		evCount = maxEventsPerSpan
	}
	events := make([]*SpanEvent, 0, evCount)
	nEvents := 0

	// Transform message events
	for _, e := range es {
		if nEvents >= maxEventsPerSpan {
			break
		}
		nEvents++
		events = append(events,
			&SpanEvent{
				Name:          e.Name,
				TimeUnixMilli: uint64(e.Time.UnixNano() / 1000),
				Attribute:     keyValues(e.Attributes),
			},
		)
	}

	return events
}

func links(links []trace.Link) []*SpanLink {
	if len(links) == 0 {
		return nil
	}

	sl := make([]*SpanLink, 0, len(links))
	for _, otLink := range links {
		// This redefinition is necessary to prevent otLink.*ID[:] copies
		// being reused -- in short we need a new otLink per iteration.
		otLink := otLink

		tid := otLink.SpanContext.TraceID().String()
		sid := otLink.SpanContext.SpanID().String()

		sl = append(sl, &SpanLink{
			TraceID:   tid,
			SpanID:    sid,
			Attribute: keyValues(otLink.Attributes),
		})
	}
	return sl
}
