package redistrace

import (
	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
)

type config struct {
	// 记录的cmd最大长度，默认128
	maxCmdLength int
	attributes   []attribute.KeyValue
	provider     trace_sdk.IProvider
}

func applyDefault(cfg *config) {
	if cfg.maxCmdLength <= 0 {
		cfg.maxCmdLength = 128
	}
}

type Option func(*config)

func WithProvider(provider trace_sdk.IProvider) Option {
	return func(c *config) {
		c.provider = provider
	}
}

func WithDatabase(index int) Option {
	return func(c *config) {
		c.attributes = append(c.attributes, semconv.DBRedisDBIndexKey.Int(index))
	}
}

func WithMaxCmdLength(maxLength int) Option {
	return func(c *config) {
		if maxLength > 0 {
			c.maxCmdLength = maxLength
		}
	}
}

func WithKeyValue(kv attribute.KeyValue) Option {
	return func(c *config) {
		c.attributes = append(c.attributes, kv)
	}
}
