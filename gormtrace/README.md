# gorm db trace plugin

前提： 已初始化trace_sdk  具体方法参考：[tracer配置&初始化](../README.md#1-tracer配置初始化)

```
import "github.com/huiweihuang/go-trace-sdk-hw/gormtrace"

// 获取gorm.DB实例后，应用插件
db.Use(gormtrace.Plugin(
    gormtrace.WithDBSystem("mysql"),  // 数据库类型
    gormtrace.WithDBName("test"), // 库名
    gormtrace.WithDBUser("root"), // 数据库用户
))
```

## 选项说明
- WithProvider 当启用了多个Trace实例时，使用该选项指定所属Provider，只用Global实例时，不需要使用该选项；多实例trace参见：[多实例Trace](../README.md#12-单应用多服务-推荐配置)