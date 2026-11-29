package middleware

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// safeJoin 将请求路径安全拼到 root 下；越界返回 false（防目录穿越）。
func safeJoin(root, reqPath string) (string, bool) {
	if root == "" {
		return "", false
	}
	// 归一化：去掉 .. 与绝对路径前缀影响
	clean := path.Clean("/" + strings.TrimPrefix(filepath.ToSlash(reqPath), "/"))
	if clean == "/" {
		clean = "/index.html"
	}
	full := filepath.Join(root, filepath.FromSlash(clean))
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", false
	}
	absFull, err := filepath.Abs(full)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(absRoot, absFull)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return absFull, true
}

// SPAFallback serves static files from the given directory and falls back
// to index.html for SPA routing (Vue3/React).
func SPAFallback(staticDir string) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		path := string(c.Request.URI().Path())

		// Skip API and health routes
		if strings.HasPrefix(path, "/api/") || path == "/health" {
			c.Next(ctx)
			return
		}

		filePath, ok := safeJoin(staticDir, path)
		if !ok {
			c.SetStatusCode(consts.StatusNotFound)
			c.Abort()
			return
		}

		if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
			c.File(filePath)
			c.Abort()
			return
		}

		// SPA fallback: serve index.html for non-file requests
		indexPath, ok := safeJoin(staticDir, "/index.html")
		if ok {
			if _, err := os.Stat(indexPath); err == nil {
				c.Header("Content-Type", "text/html; charset=utf-8")
				c.File(indexPath)
				c.Abort()
				return
			}
		}

		c.Next(ctx)
	}
}

// Static serves static files from a directory for a given URL prefix.
func Static(urlPrefix, dir string) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		path := string(c.Request.URI().Path())
		if !strings.HasPrefix(path, urlPrefix) {
			c.Next(ctx)
			return
		}

		rel := strings.TrimPrefix(path, urlPrefix)
		filePath, ok := safeJoin(dir, rel)
		if !ok {
			c.SetStatusCode(consts.StatusNotFound)
			c.Abort()
			return
		}

		if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
			c.File(filePath)
			c.Abort()
			return
		}

		c.SetStatusCode(consts.StatusNotFound)
		c.Abort()
	}
}
