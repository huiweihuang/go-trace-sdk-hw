package httpservertrace

import (
	"encoding/binary"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type ISpanContextExtractor interface {
	Extract(propagation.TextMapCarrier) *trace.SpanContext
}

type jaegerExtractor struct {
	headerName string
}

func (e *jaegerExtractor) Extract(carrier propagation.TextMapCarrier) *trace.SpanContext {
	if carrier == nil || e.headerName == "" {
		return nil
	}
	headerValue := carrier.Get(e.headerName)
	if headerValue == "" {
		return nil
	}
	value, verr := url.QueryUnescape(headerValue)
	if verr != nil {
		value = headerValue
	}

	parts := strings.Split(value, ":")
	if len(parts) != 4 {
		return nil
	}
	var (
		traceId trace.TraceID
		spanId trace.SpanID
		err error
	)
	if traceId, err = TraceIDFromString(parts[0]); err != nil {
		return nil
	}
	if spanId, err = SpanIDFromString(parts[1]); err != nil {
		return nil
	}
	if _, err = SpanIDFromString(parts[2]); err != nil {
		return nil
	}
	flags, err := strconv.ParseUint(parts[3], 10, 8)
	if err != nil {
		return nil
	}
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceId,
		SpanID: spanId,
		TraceFlags: trace.TraceFlags(flags),
	})
	return &sc
}

func TraceIDFromString(s string) (trace.TraceID, error) {
	var hi, lo uint64
	var err error
	if len(s) > 32 {
		return trace.TraceID{}, fmt.Errorf("TraceID cannot be longer than 32 hex characters: %s", s)
	} else if len(s) > 16 {
		hiLen := len(s) - 16
		if hi, err = strconv.ParseUint(s[0:hiLen], 16, 64); err != nil {
			return trace.TraceID{}, err
		}
		if lo, err = strconv.ParseUint(s[hiLen:], 16, 64); err != nil {
			return trace.TraceID{}, err
		}
	} else {
		if lo, err = strconv.ParseUint(s, 16, 64); err != nil {
			return trace.TraceID{}, err
		}
	}
	traceId := trace.TraceID{}
	binary.BigEndian.PutUint64(traceId[:8], hi)
	binary.BigEndian.PutUint64(traceId[8:], lo)
	return traceId, nil
}

func SpanIDFromString(s string) (trace.SpanID, error) {
	if len(s) > 16 {
		return trace.SpanID{}, fmt.Errorf("SpanID cannot be longer than 16 hex characters: %s", s)
	}
	id, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return trace.SpanID{}, err
	}
	spanId := trace.SpanID{}
	binary.BigEndian.PutUint64(spanId[:], id)
	return spanId, nil
}


type zipkinExtractor struct {
	headerName string
}

func (e *zipkinExtractor) Extract(carrier propagation.TextMapCarrier) *trace.SpanContext {
	if carrier == nil || e.headerName == "" {
		return nil
	}
	headerValue := carrier.Get(e.headerName)
	if headerValue == "" {
		return nil
	}
	
	contextHeader, verr := url.QueryUnescape(headerValue)
	if verr != nil {
		contextHeader = headerValue
	}

	if contextHeader == "" {
		return nil
	}

	var (
		sc       = trace.SpanContextConfig{}
		sampling string
	)

	headerLen := len(contextHeader)

	if headerLen == 1 || headerLen == 16 || headerLen == 32 {
		return nil
	} else if headerLen >= 16+16+1 {
		var high, low uint64
		pos := 0
		if string(contextHeader[16]) != "-" {
			// traceID must be 128 bits
			var err error
			high, err = strconv.ParseUint(contextHeader[0:16], 16, 64)
			if err != nil {
				return nil
			}
			pos = 16
		}

		low, err := strconv.ParseUint(contextHeader[pos:pos+16], 16, 64)
		if err != nil {
			return nil
		}

		if traceId, err := trace.TraceIDFromHex(fmt.Sprintf("%016x%016x", high, low)); err != nil {
			return nil
		} else {
			sc.TraceID = traceId
		}

		rawID, err := strconv.ParseUint(contextHeader[pos+16+1:pos+16+1+16], 16, 64)
		if err != nil {
			return nil
		}

		if spanId, err := trace.SpanIDFromHex(fmt.Sprintf("%016x", rawID)); err != nil {
			return nil
		} else {
			sc.SpanID = spanId
		}

		if headerLen > pos+16+1+16 {
			if headerLen == pos+16+1+16+1 {
				return nil
			}

			if headerLen == pos+16+1+16+1+1 {
				sampling = string(contextHeader[pos+16+1+16+1])
			} else if headerLen == pos+16+1+16+1+16 {
				return nil
			} else if headerLen == pos+16+1+16+1+1+1+16 {
				sampling = string(contextHeader[pos+16+1+16+1])

				_, err = strconv.ParseUint(contextHeader[pos+16+1+16+1+1+1:], 16, 64)
				if err != nil {
					return nil
				}
			} else {
				return nil
			}
		}
	} else {
		return nil
	}
	switch sampling {
	case "1":
		sc.TraceFlags = 1
	case "0":
		sc.TraceFlags = 0
	}

	sctx := trace.NewSpanContext(sc)
	return &sctx
}

const httpHeaderMaxSize = 200

type opencensusExtractor struct {
	headerName string
}

func (e *opencensusExtractor) Extract(carrier propagation.TextMapCarrier) *trace.SpanContext {
	if carrier == nil || e.headerName == "" {
		return nil
	}
	h := carrier.Get(e.headerName)
	if h == "" || len(h) > httpHeaderMaxSize {
		return nil
	}

	// Parse the trace id field.
	slash := strings.Index(h, `/`)
	if slash == -1 {
		return nil
	}
	var sc = trace.SpanContextConfig{}
	tid, h := h[:slash], h[slash+1:]

	if tracdId, err := TraceIDFromString(tid); err != nil {
		return nil
	} else {
		sc.TraceID = tracdId
	}

	// Parse the span id field.
	spanstr := h
	semicolon := strings.Index(h, `;`)
	if semicolon != -1 {
		spanstr, h = h[:semicolon], h[semicolon+1:]
	}
	sid, err := strconv.ParseUint(spanstr, 10, 64)
	if err != nil {
		return nil
	}
	binary.BigEndian.PutUint64(sc.SpanID[:], sid)

	// Parse the options field, options field is optional.
	if strings.HasPrefix(h, "o=") {
		o, err := strconv.ParseUint(h[2:], 10, 64)
		if err != nil {
			return nil
		}
		if o & 1 == 1 {
			sc.TraceFlags = 1
		}
	}
	sctx := trace.NewSpanContext(sc)
	return &sctx
}