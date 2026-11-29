package middleware

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/oekit/concurrency/async"
	"github.com/oekit/logx"

	"scaffold/internal/pkg/logger"
)

// Logger 访问日志（开发兜底）。生产栈优先用 oekit/middleware DefaultMiddleware。
// 保留供 gen rootMw 兼容；新代码请用 mw.AccessLog。
func Logger() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		start := time.Now()
		path := string(c.Request.URI().Path())
		method := string(c.Request.Method())

		c.Next(ctx)

		logger.Info("http_request",
			"method", method,
			"path", path,
			"status", c.Response.StatusCode(),
			"latency_ms", time.Since(start).Milliseconds(),
			"client_ip", c.ClientIP(),
		)
	}
}

// Recovery panic 恢复（生产栈优先 oekit Recovery）。
func Recovery() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("panic_recovered", logx.ErrKey, r)
				// 栈在 async 包装下更完整；此处简单返回 500 信封
				c.JSON(500, map[string]interface{}{
					"code":    1006,
					"message": "internal server error",
				})
				c.Abort()
			}
		}()
		c.Next(ctx)
	}
}

// GoSafe 托管后台任务（禁止裸 go func）。
func GoSafe(name string, fn func()) {
	async.GoSafeLabeled(name, fn)
}
