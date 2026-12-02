# gin trace middleware

前提： 已初始化trace_sdk  具体方法参考：[tracer配置&初始化](../README.md#1-tracer配置初始化)

```
import (
    "github.com/huiweihuang/go-trace-sdk-hw/gintrace"
    "github.com/huiweihuang/go-trace-sdk-hw/httpservertrace"
)

gr := gin.New()
gr.Use(
    gintrace.Middleware(
        // 选项根据需要配置
        httpservertrace.WithJaegerLinksHeader("Automath-Trace-Id"),
        httpservertrace.WithEagleeyeHeader("Eagleeye-Traceid", "Rpcid"),
        httpservertrace.WithHeaderAttributes("Trace-Id", "X-Forwarded-Host"),
        httpservertrace.WithOpenCensusLinksHeader("Opencensus-Trace"),
        httpservertrace.WithZipkinLinksHeader("Zipkin-Trace"),
    )
)
```

## [选项说明](../httpservertrace/README.md#选项说明opts)