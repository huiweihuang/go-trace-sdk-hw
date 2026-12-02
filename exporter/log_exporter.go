package exporter

import (
	"context"
	"encoding/json"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
	"sync"

	"go.opentelemetry.io/otel/sdk/trace"
)

/**
 * 输出到日志文件，json格式，适合直接采集到阿里云sls trace log store中的exporter
 */

func New(opts ...Option) (*LogExporter, error) {
	cfg, err := newConfig(opts...)
	if err != nil {
		return nil, err
	}

	enc := json.NewEncoder(cfg.Writer)

	return &LogExporter{
		encoder:     enc,
		spansToJson: cfg.Formmater,
	}, nil
}

type LogExporter struct {
	encoder   *json.Encoder
	encoderMu sync.Mutex

	stoppedMu   sync.RWMutex
	stopped     bool
	spansToJson Formatter
}

func (e *LogExporter) ExportSpans(ctx context.Context, spans []trace.ReadOnlySpan) error {
	e.stoppedMu.RLock()
	stopped := e.stopped
	e.stoppedMu.RUnlock()
	if stopped {
		return nil
	}

	if len(spans) == 0 {
		return nil
	}
	var newSpans []trace.ReadOnlySpan
	for _, v := range spans {
		if len(v.Events()) > 0 {
			for _, ve := range v.Events() {
				for _, va := range ve.Attributes {
					if va.Value.AsString() == redis.Nil.Error() || va.Value.AsString() == gorm.ErrRecordNotFound.Error() {
						continue
					} else {
						newSpans = append(newSpans, v)
					}
				}
			}
		}
	}

	stubs := e.spansToJson(newSpans)

	e.encoderMu.Lock()
	defer e.encoderMu.Unlock()
	for i := range stubs {
		stub := &stubs[i]

		// Encode span stubs, one by one
		if err := e.encoder.Encode(stub); err != nil {
			return err
		}
	}
	return nil
}

func (e *LogExporter) Shutdown(ctx context.Context) error {
	e.stoppedMu.Lock()
	e.stopped = true
	e.stoppedMu.Unlock()

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	return nil
}

func (e *LogExporter) MarshalLog() interface{} {
	return struct {
		Type           string
		WithTimestamps bool
	}{
		Type:           "stdout",
		WithTimestamps: true,
	}
}
