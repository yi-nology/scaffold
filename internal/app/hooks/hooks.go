// Package hooks 执行 scaffold.yaml 中的 pre/post shell 钩子。
// 仅在写入目录路径（CLI GenerateToDirectory）后调用；ZIP API 默认不跑网络型 hook。
package hooks

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oekit/logx"

	"scaffold/internal/conf"
)

// Options 控制钩子行为。
type Options struct {
	// AutoGoTidy 为 true 且存在 go.mod、未配置 post 时自动 `go mod tidy`。
	AutoGoTidy bool
	// Timeout 单条命令超时（缺省 3m）。
	Timeout time.Duration
	// ExtraEnv 附加环境变量（KEY=VAL）。
	ExtraEnv []string
}

// ProjectRoot 推断项目根：优先 outputDir/<project_name>，否则 outputDir。
func ProjectRoot(outputDir string, vars map[string]any) string {
	if name, ok := vars["project_name"].(string); ok && strings.TrimSpace(name) != "" {
		p := filepath.Join(outputDir, name)
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			return p
		}
	}
	return outputDir
}

// RunPre 写盘前钩子（可选）。
func RunPre(projectRoot string, h conf.Hook, opts Options) error {
	cmd := strings.TrimSpace(h.Pre)
	if cmd == "" {
		return nil
	}
	return runShell(projectRoot, cmd, opts)
}

// RunPost 写盘后钩子：显式 hooks.post，否则可选 auto go mod tidy。
func RunPost(projectRoot string, h conf.Hook, opts Options) error {
	if opts.Timeout <= 0 {
		opts.Timeout = 3 * time.Minute
	}
	cmd := strings.TrimSpace(h.Post)
	if cmd == "" {
		if !opts.AutoGoTidy {
			return nil
		}
		if _, err := os.Stat(filepath.Join(projectRoot, "go.mod")); err != nil {
			return nil
		}
		return runCmd(projectRoot, opts, "go", "mod", "tidy")
	}
	for _, line := range strings.Split(cmd, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := runShell(projectRoot, line, opts); err != nil {
			return err
		}
	}
	return nil
}

// RunAuto 若未配置 post 且存在 go.mod，自动 go mod tidy（CLI 默认开）。
func RunAuto(projectRoot string, h conf.Hook, opts Options) error {
	opts.AutoGoTidy = true
	return RunPost(projectRoot, h, opts)
}

func runShell(dir, line string, opts Options) error {
	return runCmd(dir, opts, "sh", "-c", line)
}

func runCmd(dir string, opts Options, name string, args ...string) error {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), opts.ExtraEnv...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	logx.Info("hook start", "dir", dir, "cmd", name+" "+strings.Join(args, " "))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("hook %q failed in %s: %w", name+" "+strings.Join(args, " "), dir, err)
	}
	logx.Info("hook ok", "dir", dir)
	return nil
}
