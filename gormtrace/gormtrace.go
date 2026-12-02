package gormtrace

import (
	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

const (
	tracingBeforeName = "tracing:before"
	tracingAfterName  = "tracing:after"
	dbSpanKey         = "__gorm_span"
)

// 创建gorm db 的trace中间件 gorm.DB.Use this plugin
func Plugin(opts ...Option) gorm.Plugin {
	cfg := config{attributes: make([]attribute.KeyValue, 0, 3)}
	for _, option := range opts {
		option(&cfg)
	}
	return &dbTracingPlugin{
		config: cfg,
	}
}

type dbTracingPlugin struct {
	config
}

func (p *dbTracingPlugin) Name() string {
	return "dbTracingPlugin"
}

func (p *dbTracingPlugin) Initialize(db *gorm.DB) error {
	db.Callback().Create().Before("gorm:before_create").Register(tracingBeforeName, p.dbBefore("create"))
	db.Callback().Query().Before("gorm:query").Register(tracingBeforeName, p.dbBefore("query"))
	db.Callback().Delete().Before("gorm:before_delete").Register(tracingBeforeName, p.dbBefore("delete"))
	db.Callback().Update().Before("gorm:setup_reflect_value").Register(tracingBeforeName, p.dbBefore("reflect"))
	db.Callback().Row().Before("gorm:row").Register(tracingBeforeName, p.dbBefore("row"))
	db.Callback().Raw().Before("gorm:raw").Register(tracingBeforeName, p.dbBefore("raw"))

	db.Callback().Create().After("gorm:after_create").Register(tracingAfterName, p.dbAfter)
	db.Callback().Query().After("gorm:after_query").Register(tracingAfterName, p.dbAfter)
	db.Callback().Delete().After("gorm:after_delete").Register(tracingAfterName, p.dbAfter)
	db.Callback().Update().After("gorm:after_update").Register(tracingAfterName, p.dbAfter)
	db.Callback().Row().After("gorm:row").Register(tracingAfterName, p.dbAfter)
	db.Callback().Raw().After("gorm:raw").Register(tracingAfterName, p.dbAfter)
	return nil
}

func (p *dbTracingPlugin) dbBefore(action string) func(*gorm.DB) {
	var tracer trace.Tracer
	if p.provider != nil {
		tracer = p.provider.Tracer()
	} else {
		tracer = trace_sdk.GlobalTracer()
	}
	return func(d *gorm.DB) {
		_, span := tracer.Start(
			d.Statement.Context,
			"gorm:"+action,
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(p.attributes...),
			trace.WithAttributes(semconv.DBOperationKey.String(action)),
		)
		if span != nil {
			d.InstanceSet(dbSpanKey, span)
		}
	}
}

func (p *dbTracingPlugin) dbAfter(d *gorm.DB) {
	spanValue, has := d.InstanceGet(dbSpanKey)
	if has && spanValue != nil {
		span := spanValue.(trace.Span)
		if span != nil {
			defer span.End()

			if d.Error != nil {
				span.RecordError(d.Error)
			}
			sql := d.Dialector.Explain(d.Statement.SQL.String(), d.Statement.Vars...)
			span.SetAttributes(semconv.DBStatementKey.String(sql))
		}
	}
}
