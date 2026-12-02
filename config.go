package trace_sdk

import (
	"io"
	"time"
)

type Config struct {
	// 服务分组
	ServiceNamespace string
	// 服务名
	ServiceName      string
	// 服务版本，建议以commit sha标记
	ServiceVersion   string
	// 运行环境 online dev test等
	Environment      string
	// 时间戳单位 ms us ns 默认：us
	TimestampUnit string
	// trace信息输出文件 stdout则输出到控制台
	TraceOutput      string
	// 是否启用trace信息文件轮转
	Rotate           bool
	// 轮转文件最长保留时间，默认 30天
	MaxAge           time.Duration
	// 轮转文件分割时长 默认 1天
	RotationTime	time.Duration
	// trace输出接口，未指定TraceOutput时生效
	TraceWriter io.Writer
}

func applyDefault(cfg *Config) {
	if cfg.TimestampUnit == "" {
		cfg.TimestampUnit = "us"
	}
	if cfg.MaxAge <= 0 {
		cfg.MaxAge = time.Hour * 30 * 24
	}
	if cfg.RotationTime <= 0 {
		cfg.RotationTime = time.Hour * 24
	}
}