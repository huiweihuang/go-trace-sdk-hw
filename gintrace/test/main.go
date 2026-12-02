package main

import (
	"context"
	"fmt"

	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"github.com/huiweihuang/go-trace-sdk-hw/gintrace"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func main() {
	trace_sdk.StartGlobal(trace_sdk.Config{TraceOutput: "stdout"})
	defer trace_sdk.ShutdownGlobal(context.Background())
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	gr := gin.New()
	gr.Use(gintrace.Middleware())
	gr.GET("/test", func(gc *gin.Context) {
		span := trace.SpanFromContext(gc.Request.Context())
		b, _ := span.SpanContext().MarshalJSON()
		fmt.Println(string(b))
		gc.String(200, "ok")
	})
	gr.Run(":8083")
}
