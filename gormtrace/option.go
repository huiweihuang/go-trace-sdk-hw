package gormtrace

import (
	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
)

type config struct {
	attributes []attribute.KeyValue
	provider   trace_sdk.IProvider
}

type Option func(*config)

func WithProvider(provider trace_sdk.IProvider) Option {
	return func(c *config) {
		c.provider = provider
	}
}

func WithDBSystem(systemName string) Option {
	return func(c *config) {
		c.attributes = append(c.attributes, semconv.DBSystemKey.String(systemName))
	}
}

func WithDBName(dbName string) Option {
	return func(c *config) {
		c.attributes = append(c.attributes, semconv.DBNameKey.String(dbName))
	}
}

func WithDBUser(dbUser string) Option {
	return func(c *config) {
		c.attributes = append(c.attributes, semconv.DBUserKey.String(dbUser))
	}
}

func WithKeyValue(kv attribute.KeyValue) Option {
	return func(c *config) {
		c.attributes = append(c.attributes, kv)
	}
}
