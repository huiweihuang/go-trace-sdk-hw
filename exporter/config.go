package exporter

import (
	"fmt"
	"io"
	"os"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"go.opentelemetry.io/otel/sdk/trace"
)

var (
	defaultWriter = os.Stdout
	defaultFormatter = func(spans []trace.ReadOnlySpan) []interface{} {
		if len(spans) == 0 {
			return nil
		}
		objs := make([]interface{}, 0, len(spans))
		for _, s := range spans {
			objs = append(objs, s)
		}
		return objs
	}
	tsUnitsDiv = map[string]int64{
		"ms": 1000000,
		"us": 1000,
		"μs": 1000,
		"ns": 1,
	}
)

type config struct {
	Writer io.Writer
	Formmater Formatter
}

func newConfig(options ...Option) (*config, error) {
	cfg := config{
		Writer:      defaultWriter,
		Formmater: defaultFormatter,
	}
	for _, opt := range options {
		err := opt(&cfg)
		if err != nil {
			return &cfg, nil
		}
	}
	return &cfg, nil
}

type Option func(*config) error

type RotateOption struct {
	MaxAge time.Duration
	RotationTime time.Duration
}

func WithRotate(out string, opt RotateOption) Option {
	return func(c *config) error {
		rlog, err := rotatelogs.New(
			out,
			rotatelogs.WithMaxAge(opt.MaxAge),
			rotatelogs.WithRotationTime(opt.RotationTime),
		)
		if err != nil {
			return err
		}
		c.Writer = rlog
		return nil
	}
}

func WithWriter(wr io.Writer) Option {
	return func(c *config) error {
		c.Writer = wr
		return nil
	}
}

func WithOutput(output string) Option {
	return func(c *config) error {
		if output == "stdout" {
			c.Writer = os.Stdout
		} else if output == "stderr" {
			c.Writer = os.Stderr
		} else {
			fw, err := os.OpenFile(output, os.O_CREATE | os.O_RDWR | os.O_APPEND, os.ModeAppend | os.ModePerm)
			if err != nil {
				return err
			}
			c.Writer = fw
		}
		return nil
	}
}

type Formatter func(spans []trace.ReadOnlySpan) []interface{}

func WithFormatter(f Formatter) Option {
	return func(c *config) error {
		c.Formmater = f
		return nil
	}
}

func WithFormatterCamel(timestampUnit string) Option {
	return func(c *config) error {
		var timestampNanoDivide int64
		timestampNanoDivide, ok := tsUnitsDiv[timestampUnit]
		if !ok {
			return fmt.Errorf("%s is invalid timestamp unit", timestampUnit)
		}
		c.Formmater = func(spans []trace.ReadOnlySpan) []interface{} {
			return SpanStubsFromReadOnlySpans(spans, timestampNanoDivide)
		}
		return nil
	}
}

func WithFormatter4AliyunSLSTrace() Option {
	return WithFormatterCamel("us")
}