# http server trace

适合用net/http做server以及使用http.Handler处理请求的场景

前提： 已初始化trace_sdk  具体方法参考：[tracer配置&初始化](../README.md#1-tracer配置初始化)

## 1. HandlerProxy(handler http.Handler, opts ...Option) http.Handler
代理原handler，实现trace解析&埋点
```
import "github.com/huiweihuang/go-trace-sdk-hw/httpservertrace"

handler := httpservertrace.HandlerProxy(
    http.DefaultServeMux,
    // 选项根据需要配置，具体说明参见 选项说明opts：
    httpservertrace.WithDefaultPropagator(),
    httpservertrace.WithJaegerLinksHeader("Automath-Trace-Id"),
    httpservertrace.WithEagleeyeHeader("Eagleeye-Traceid", "Rpcid"),
    httpservertrace.WithHeaderAttributes("Trace-Id", "X-Forwarded-Host"),
    httpservertrace.WithOpenCensusLinksHeader("Opencensus-Trace"),
    httpservertrace.WithZipkinLinksHeader("Zipkin-Trace"),
)
http.ListenAndServe(":8080", handler)
```

## 2. HandlerMiddleware(opts ...Option) HandlerMiddlewareFunc
中间件模式实现trace解析&埋点；适合对http handler做了一定封装的场景
`HandlerMiddlewareFunc func (http.Handler) http.Handler`
```
import (
    "github.com/huiweihuang/go-trace-sdk-hw/httpservertrace"
    "github.com/go-chi/chi"
)

r := chi.NewRouter()
r.Use(
    httpservertrace.HandlerMiddleware(
        httpservertrace.WithJaegerLinksHeader("Automath-Trace-Id"),
        httpservertrace.WithEagleeyeHeader("Eagleeye-Traceid", "Rpcid"),
        httpservertrace.WithHeaderAttributes("Trace-Id", "X-Forwarded-Host"),
        httpservertrace.WithOpenCensusLinksHeader("Opencensus-Trace"),
        httpservertrace.WithZipkinLinksHeader("Zipkin-Trace"),
    )
)
http.ListenAndServe(":8080", r)
```

## 3. HandleFunc(handle func(http.ResponseWriter, *http.Request), opts ...Option) func(http.ResponseWriter, *http.Request)
代理原handle func，实现trace解析&埋点。适合单路由【不推荐】
```
http.HandleFunc("/test", httpservertrace.HandleFunc(
    func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
    },
    httpservertrace.WithRouteName("test"),
    httpservertrace.WithJaegerLinksHeader("Automath-Trace-Id"),
))
```

## 选项说明opts：
 - WithProvider 当启用了多个Trace实例时，使用该选项指定所属Provider，只用Global实例时，不需要使用该选项；多实例trace参见：[多实例Trace](../README.md#12-单应用多服务-推荐配置)
 - 使用With{XXX}Propagator 或 WithPropagators 指定如何解析上游trace信息；指定多个时，按顺序解析，以最后一个解析到的有效的trace信息为准
   - WithDefaultPropagator 使用opentelemetry默认协议解析trace信息
   - WithJaegerPropagator  使用jaeger协议提取trace信息
   - WithZipkinPropagator  使用zipkin协议提取trace信息
   - WithOpencensusPropagator  使用opencensus协议提取trace信息
   - WithPropagators       使用自定义的trace信息提取接口
 - 如上游携带了多份不同的trace信息（注：一般是上游留的坑），WithPropagators只能跟随一份trace，其余trace信息可用 With{XXX}LinksHeader 选项记录到links中，支持如下协议：
    - WithJaegerLinksHeader     jaeger协议请求头
    - WithZipkinLinksHeader     zipkin协议请求头
    - WithOpenCensusLinksHeader opencensus协议请求头
 - 或不兼容上游trace协议(如：Eagleeye) 可用 WithHeaderAttributes 将trace信息记录到 attribute中