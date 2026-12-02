# http transport roundtripper trace

前提： 已初始化trace_sdk  具体方法参考：[tracer配置&初始化](../README.md#1-tracer配置初始化)

## 1. resty client
```
import (
    "github.com/huiweihuang/go-trace-sdk-hw/roundtriptrace"
    "github.com/go-resty/resty/v2"
)

// 创建复用的resty http client
refResty := resty.New()
// 1. 替换transport为代理, 采用以trace-context 标准注入trace信息到请求头的Propagator。 更多选项参见 option.go
refResty.GetClient().Transport = roundtriptrace.TraceTransportProxy(
    refResty.GetClient().Transport,
    // trace注入协议, 更多选项参见 选项说明
    roundtriptrace.WithDefaultPropagator(),
)

// 发请求
func SendRequest(ctx context.Context) {
    rc := resty.NewWithClient(refResty.GetClient())
    // 2. SetContext传入携带根trace span的上下文，否则trace关系无法保障
    res, err := rc.R().SetContext(ctx).Get(ts.URL)
}
```

## 2. elasticsearch
`代理es client的http client transport实现trace埋点`
- 代理transport实现trace埋点【推荐】
```
import (
    "github.com/olivere/elastic/v6"
    "github.com/huiweihuang/go-trace-sdk-hw/roundtriptrace"
)

// 示例http client参数，非trace要求
func createTransport(localAddr net.Addr) *http.Transport {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		DualStack: true,
	}
	if localAddr != nil {
		dialer.LocalAddr = localAddr
	}
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		MaxIdleConnsPerHost:   runtime.GOMAXPROCS(0) + 1,
	}
}
httpClient := http.Client{
    Transport: createTransport(nil),
}

// 替换transport为代理
httpClient.Transport = roundtriptrace.TraceTransportProxy(httpClient.Transport, roundtriptrace.WithDBSystem("elasticsearch"))

client, err := elastic.NewClient(
    elastic.SetURL(ts.URL),
    elastic.SetHttpClient(httpClient),
    elastic.SetHealthcheck(false),
    elastic.SetSniff(false),
)
// ... 
```

- 使用默认http client
```
import (
    "github.com/olivere/elastic/v6"
    "github.com/huiweihuang/go-trace-sdk-hw/roundtriptrace"
)

httpClient := roundtriptrace.DefaultHttpClientWithTrace(roundtriptrace.WithDBSystem("elasticsearch"))

client, err := elastic.NewClient(
    elastic.SetURL(ts.URL),
    elastic.SetHttpClient(httpClient),
    elastic.SetHealthcheck(false),
    elastic.SetSniff(false),
)
// ... 
```

## 选项说明
- WithTransport 使用指定的RoundTripper执行http事务
- WithProvider 当启用了多个Trace实例时，使用该选项指定所属Provider，只用Global实例时，不需要使用该选项；多实例trace参见：[多实例Trace](../README.md#12-单应用多服务-推荐配置)
- WithDBSystem  设置数据库类型名称，访问数据库设施时建议添加
- WithKeyValue  添加trace上报属性
- trace信息注入相关：
  - WithDefaultPropagator      使用opentelemetry默认的propagator
  - WithJaegerPropagator       使用jaeger协议propagator
  - WithZipkinPropagator       使用zipkin协议propagator
  - WithOpencensusPropagator   使用opencensus协议propagator
  - WithPropagator             使用自定义的propagator
  - WithDynamicPropagator      根据请求信息决定使用何种propagator; 会优先使用该选项决定的propagator，如果提供的函数返回nil，则使用上述配置项的接口
  ```
    import "github.com/huiweihuang/go-trace-sdk-hw/roundtriptrace"

    // xx.com 的请求使用zipkin协议，其余使用jaeger协议
    roundtriptrace.TraceTransportProxy(
		transport, 
		roundtriptrace.WithDynamicPropagator(func(r *http.Request) propagation.TextMapPropagator {
			if r.URL.Host == "xx.com" {
				injector := inject.MakeZipkinInjector("zipkinHead")
				return inject.MakeInjectPropagator(injector)
			}
			return nil
		}),
		WithJaegerPropagator("jaegerHeader"),
	)
  ```