package redistrace

import (
	"context"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"github.com/go-redis/redis/v8"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
	"go.opentelemetry.io/otel/trace"
)

// 创建redis client trace Hook
func Hook(opts ...Option) redis.Hook {
	cfg := config{attributes: make([]attribute.KeyValue, 0, 2)}
	applyDefault(&cfg)
	for _, option := range opts {
		option(&cfg)
	}
	return &redisTraceHook{config: cfg}
}

type redisTraceHook struct {
	config
}

func (h *redisTraceHook) BeforeProcess(ctx context.Context, cmd redis.Cmder) (context.Context, error) {
	cmdStr := []rune(cmd.String())
	if len(cmdStr) > h.maxCmdLength {
		cmdStr = cmdStr[:h.maxCmdLength]
		cmdStr = append(cmdStr, []rune("...")...)
	}

	newCtx, _ := h.tracer().Start(
		ctx,
		"redis:"+cmd.FullName(),
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(h.config.attributes...),
		trace.WithAttributes(
			semconv.DBSystemRedis,
			semconv.DBStatementKey.String(string(cmdStr)),
		),
	)
	return newCtx, nil
}

func (h *redisTraceHook) AfterProcess(ctx context.Context, cmd redis.Cmder) error {
	span := trace.SpanFromContext(ctx)
	defer span.End()
	if err := cmd.Err(); err != nil && err != redis.Nil {
		span.RecordError(err)
	}
	return nil
}

func (h *redisTraceHook) tracer() trace.Tracer {
	var tracer trace.Tracer
	if h.provider != nil {
		tracer = h.provider.Tracer()
	} else {
		tracer = trace_sdk.GlobalTracer()
	}
	return tracer
}

func (h *redisTraceHook) BeforeProcessPipeline(ctx context.Context, cmds []redis.Cmder) (context.Context, error) {
	cmdStr := make([]rune, 0, h.maxCmdLength+3)
	for _, cmd := range cmds {
		cStr := []rune(cmd.String())
		if len(cmdStr)+len(cStr) > h.maxCmdLength {
			needSize := h.maxCmdLength - len(cmdStr)
			cmdStr = append(cmdStr, cStr[:needSize]...)
			cmdStr = append(cmdStr, []rune("...")...)
		} else {
			cmdStr = append(cmdStr, cStr...)
			cmdStr = append(cmdStr, []rune(" ")...)
		}
	}
	newCtx, _ := h.tracer().Start(
		ctx,
		"redis:pipeline",
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(h.config.attributes...),
		trace.WithAttributes(
			semconv.DBSystemRedis,
			semconv.DBStatementKey.String(string(cmdStr)),
		),
	)
	return newCtx, nil
}

func (h *redisTraceHook) AfterProcessPipeline(ctx context.Context, cmds []redis.Cmder) error {
	span := trace.SpanFromContext(ctx)
	defer span.End()
	for _, cmd := range cmds {
		if err := cmd.Err(); err != nil && err != redis.Nil {
			span.RecordError(err)
			break
		}
	}
	return nil
}
