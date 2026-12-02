# 链路追踪sdk

以opentelemetry为基准，提供常用场景全自动埋点的trace sdk
- http server 支持请求源trace协议为jaeger、zipkin、opensus
- 服务调用支持按jaeger、zipkin、opensus协议注入
- trace信息以json格式输出，支持配置json字段和输出目标

## 1. tracer配置&初始化
### 1.1 单应用单服务-推荐配置
`适用于单个应用启单个服务的场景(大多数)`
```
import "github.com/huiweihuang/go-trace-sdk-hw"

// 在应用启动代码中加入如下逻辑
trace_sdk.StartGlobal(trace_sdk.Config{
  ServiceNamespace: "demo_observability", // 服务命名空间，区分团队
  ServiceName: "trace_test", // 服务名
  ServiceVersion: "v0.1", // 服务版本号，建议已git commit hash 或 tag作为版本号，返回追溯代码
  Environment: "dev", // 环境类型 online dev test等
  TraceOutput: "/home/logs/xeslog/xx.%Y%m%d.trace", // trace存储文件 ·%Y%m%d·是轮转格式；如果想直接输出到控制台，使用 stdout
  Rotate: true, // 是否进行日志文件轮转
})

// 应用退出时
defer trace_sdk.ShutdownGlobal(context.Background())
```

### 1.2 单应用多服务-推荐配置
`适用于在单个应用中启动了多个服务的场景`
```
import "github.com/huiweihuang/go-trace-sdk-hw"

var AppTraceProvider trace_sdk.IProvider

// 在应用启动代码中加入如下逻辑
AppTraceProvider, _ = trace_sdk.Start(trace_sdk.Config{
  ServiceNamespace: "demo_observability", // 服务命名空间，区分团队
  ServiceName: "trace_test", // 服务名
  ServiceVersion: "v0.1", // 服务版本号，建议已git commit hash 或 tag作为版本号，返回追溯代码
  Environment: "dev", // 环境类型 online dev test等
  TraceOutput: "/home/logs/xeslog/xx.%Y%m%d.trace", // trace存储文件 ·%Y%m%d·是轮转格式；如果想直接输出到控制台，使用 stdout
  Rotate: true, // 是否进行日志文件轮转
})

// 在需要埋点的场景使用该Provider
AppTraceProvider.Tracer().Start(..) // 创建span
xx.WithProvider(AppTraceProvider) // 中间件指定provider (httpservertrace、redistrace、gormtrace、roundtriptrace)

// 应用退出时
AppTraceProvider.ShutdownGlobal(context.Background())
```

### 1.3 更多配置
`如果想配置更多参数，可按opentelemetry库，在 Start 函数第2个参数中传入 TracerProviderOption`

## 2. 埋点场景
### 2.1 http server
- [gin trace](gintrace/README.md)
- [net/http](httpservertrace/README.md)
### 2.2 存储访问
- [gorm trace](gormtrace/README.md)
- [go-redis](redistrace/README.md)
- [elastic](roundtriptrace/README.md#2-elasticsearch)
### 2.3 服务客户端
- [go-resty](roundtriptrace/README.md#1-resty-client)


## 附
## trace架构
![](trace_arch.png)
## trace json 格式
```
{
	"name": "GET http://127.0.0.1:53027",
	"otlp.name": "tal-go-sdk",
	"otlp.version": "0.1",
	"service": "",
	"host": "yangkun12-pc",
	"resource": {
		"environment": "",
		"host.name": "yangkun12-pc",
		"otlp.name": "tal-go-sdk",
		"otlp.version": "0.1",
		"service.name": "",
		"service.namespace": "",
		"service.version": "",
		"telemetry.sdk.language": "go",
		"telemetry.sdk.name": "opentelemetry",
		"telemetry.sdk.version": "1.8.0"
	},
	"kind": 3,
	"traceID": "b991b480c84555a8c63ddcaadec03c1d",
	"spanID": "170a77615577af8f",
	"parentSpanID": "d6a685f0fe703989",
	"start": 1658891569486985,
	"end": 1658891569490385,
	"duration": 3400,
	"statusCode": "Unset",
	"statusMessage": "",
	"traceState": "",
	"attribute": {
		"http.flavor": "1.1",
		"http.host": "127.0.0.1:53027",
		"http.method": "GET",
		"http.scheme": "http",
		"http.status_code": 200,
		"http.url": "http://127.0.0.1:53027",
		"http.user_agent": "go-resty/2.7.0 (https://github.com/go-resty/resty)",
		"net.host.ip": "127.0.0.1",
		"net.host.port": 53027,
		"net.transport": "ip_tcp"
	},
	"logs": [{
		"name": "DoSomething",
		"attribute": {
			"arg1": "xx"
		},
		"time": 1658905849341592
	}],
	"links": [{
		"traceID": "6e66ff1f6584d2955187b0298ee790e5",
		"spanID": "4b885a2139b1cdfa",
		"traceState": "",
		"attribute": {
			"rel": "parent"
		}
	}]
}
```

