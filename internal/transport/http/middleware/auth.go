package middleware

import (
	"context"
	"crypto/subtle"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// Auth 可选 API 认证：accessKey 为空则放行。
// 比较使用常数时间，避免时序侧信道。
func Auth(accessKey string) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		if accessKey == "" {
			c.Next(ctx)
			return
		}

		candidates := []string{
			strings.TrimPrefix(string(c.GetHeader("Authorization")), "Bearer "),
			string(c.GetHeader("X-Access-Key")),
			c.Query("access_key"),
		}

		for _, cand := range candidates {
			if cand == "" {
				continue
			}
			if subtle.ConstantTimeCompare([]byte(cand), []byte(accessKey)) == 1 {
				c.Next(ctx)
				return
			}
		}

		c.JSON(consts.StatusUnauthorized, map[string]interface{}{
			"code":    1002,
			"message": "unauthorized: invalid or missing access key",
		})
		c.Abort()
	}
}
