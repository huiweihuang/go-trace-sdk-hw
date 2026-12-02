# redis trace hook

前提： 已初始化trace_sdk  具体方法参考：[tracer配置&初始化](../README.md#1-tracer配置初始化)

```
import "github.com/huiweihuang/go-trace-sdk-hw/redistrace"

// 创建redis.Client实例后，添加钩子
redisClient.AddHook(redistrace.Hook(redistrace.WithDatabase(0)))
```

## 选项说明
- WithProvider 当启用了多个Trace实例时，使用该选项指定所属Provider，只用Global实例时，不需要使用该选项；多实例trace参见：[多实例Trace](../README.md#12-单应用多服务-推荐配置)