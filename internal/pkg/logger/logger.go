// Package logger 基于 oekit/logx 的薄封装（kv 结构化日志）。
// 业务侧统一 logx 风格：Info("msg", "key", val)；错误字段用 logx.ErrKey。
package logger

import (
	"context"
	"os"

	"github.com/oekit/logx"
)

// Init 初始化默认 logger 并 SetDefault；LOG_LEVEL 环境变量由 logx 生效。
func Init(serviceName string) logx.Logger {
	if serviceName == "" {
		serviceName = "scaffold"
	}
	l := logx.NewSlogLogger(serviceName)
	logx.SetDefault(l)
	return l
}

// InitDefault CLI/测试用默认 logger（未加载配置时）。
func InitDefault() {
	Init("scaffold")
}

func Debug(msg string, kv ...any) { logx.Debug(msg, kv...) }
func Info(msg string, kv ...any)  { logx.Info(msg, kv...) }
func Warn(msg string, kv ...any)  { logx.Warn(msg, kv...) }
func Error(msg string, kv ...any) { logx.Error(msg, kv...) }

func CtxDebug(ctx context.Context, msg string, kv ...any) { logx.CtxDebug(ctx, msg, kv...) }
func CtxInfo(ctx context.Context, msg string, kv ...any)  { logx.CtxInfo(ctx, msg, kv...) }
func CtxWarn(ctx context.Context, msg string, kv ...any)  { logx.CtxWarn(ctx, msg, kv...) }
func CtxError(ctx context.Context, msg string, kv ...any) { logx.CtxError(ctx, msg, kv...) }

// Fatal 打印后退出（logx 无 Fatal，避免库内 exit）。
func Fatal(msg string, kv ...any) {
	logx.Error(msg, kv...)
	os.Exit(1)
}

// Sync 兼容旧调用（logx 默认 stdout 无需 flush）。
func Sync() {}

// ErrKey 与 logx 对齐。
const ErrKey = logx.ErrKey
