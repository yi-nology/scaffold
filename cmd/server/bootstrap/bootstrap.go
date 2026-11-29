package bootstrap

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/protocol/consts"

	appcontainer "scaffold/internal/app"
	taskservice "scaffold/internal/app/task"
	tmplservice "scaffold/internal/app/template"
	"scaffold/internal/conf"
	"scaffold/internal/pkg/logger"
	"scaffold/internal/repo/db"
	"scaffold/internal/repo/db/dao"
	"scaffold/internal/repo/db/model"
	redisclient "scaffold/internal/repo/redis"
	"scaffold/internal/repo/redis/cache"
	"scaffold/internal/transport/http/handler"
	"scaffold/internal/transport/http/middleware"

	genrouter "scaffold/gen/http/router"
)

func Bootstrap() (*server.Hertz, error) {
	// Step 1: Init config
	if err := initConfig(); err != nil {
		return nil, fmt.Errorf("init config: %w", err)
	}

	// Step 2: Init logger
	if err := initLogger(); err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}

	// Step 3: Init database (optional)
	if err := initDatabase(); err != nil {
		logger.Warn("Database init failed, running without persistence: " + err.Error())
	}

	// Step 4: Init Redis (optional)
	if err := initRedis(); err != nil {
		logger.Warn("Redis init failed, running without Redis cache: " + err.Error())
	}

	// Step 5: Init services
	initServices()

	// Step 6: Init HTTP server
	h := initServer()

	return h, nil
}

func Cleanup() {
	logger.Info("Cleaning up resources...")
	db.Close()
	redisclient.Close()
	logger.Sync()
}

func initConfig() error {
	return conf.Init()
}

func initLogger() error {
	cfg := conf.GlobalConfig
	return logger.Init(&logger.Config{
		Level:      cfg.Log.Level,
		Filename:   cfg.Log.Filename,
		MaxSize:    cfg.Log.MaxSize,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAge:     cfg.Log.MaxAge,
		Compress:   cfg.Log.Compress,
	})
}

func initDatabase() error {
	cfg := conf.GlobalConfig
	if !cfg.Database.Enable {
		return nil
	}

	if err := db.Init(&cfg.Database); err != nil {
		return err
	}

	if err := db.AutoMigrate(&model.TemplateModel{}); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	logger.Info("Database connected successfully")
	return nil
}

func initRedis() error {
	cfg := conf.GlobalConfig
	if !cfg.Redis.Enable {
		return nil
	}

	if err := redisclient.Init(&cfg.Redis); err != nil {
		return err
	}

	logger.Info("Redis connected successfully")
	return nil
}

func initServices() {
	cfg := conf.GlobalConfig

	tmplOpts := []tmplservice.ServiceOption{}

	if db.DB != nil {
		repo := dao.NewGormTemplateRepository(db.DB)
		tmplOpts = append(tmplOpts, tmplservice.WithRepository(repo))
	}

	templateCache := cache.NewTemplateCache(cfg.Server.CacheDir, cfg.Redis.Enable)
	tmplOpts = append(tmplOpts, tmplservice.WithCache(templateCache))

	roots := append([]string{cfg.Template.StoragePath}, cfg.Template.ExtraPaths...)
	roots = append(roots, cfg.Template.AllowedDirs...)
	tmplOpts = append(tmplOpts, tmplservice.WithAllowedRoots(roots...))

	tmplSvc := tmplservice.NewService(cfg.Server.CacheDir, tmplOpts...)
	taskSvc := taskservice.NewService()

	if err := tmplSvc.LoadFromDatabase(); err != nil {
		logger.Warn("Failed to load templates from database: " + err.Error())
	}

	// 自动发现本地模板：storage_path 一级子目录 + extra_paths（如 cloudwego-template）
	if err := tmplSvc.LoadLocalTemplates(cfg.Template.StoragePath, cfg.Template.ExtraPaths...); err != nil {
		logger.Warn("Failed to load local templates: " + err.Error())
	}
	logger.Info(fmt.Sprintf("Local template scan done storage=%s extra=%v count=%d",
		cfg.Template.StoragePath, cfg.Template.ExtraPaths, len(tmplSvc.ListTemplates())))

	appcontainer.Container = &appcontainer.ServiceContainer{
		TemplateService: tmplSvc,
		TaskService:     taskSvc,
	}

	logger.Info("Services initialized successfully")
}

func initServer() *server.Hertz {
	cfg := conf.GlobalConfig
	addr := cfg.GetServerAddr()

	h := server.Default(server.WithHostPorts(addr))

	// Use Hz-generated router registration (routes + middleware defined in gen/)
	genrouter.GeneratedRegister(h)

	// 本地模板重载（未进 IDL，bootstrap 直挂）；配置了 access_key 时要求认证
	reloadH := []app.HandlerFunc{handler.ReloadTemplates}
	if cfg.HasAccessKey() {
		reloadH = []app.HandlerFunc{middleware.Auth(cfg.Security.AccessKey), handler.ReloadTemplates}
	}
	h.POST("/api/templates/reload", reloadH...)

	// 前端静态资源：STATIC_DIR 或 ./web/dist 存在时挂 SPA（生产单二进制）
	// 用 NoRoute 兜底，避免劫持已注册 API 路由
	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "web/dist"
	}
	if fi, err := os.Stat(staticDir); err == nil && fi.IsDir() {
		if _, err := os.Stat(filepath.Join(staticDir, "index.html")); err == nil {
			spa := middleware.SPAFallback(staticDir)
			h.NoRoute(func(ctx context.Context, c *app.RequestContext) {
				// 未命中路由时交给 SPA（API 前缀直接 404 JSON）
				path := string(c.Request.URI().Path())
				if strings.HasPrefix(path, "/api/") {
					c.JSON(consts.StatusNotFound, map[string]interface{}{
						"code":    1004,
						"message": "not found",
					})
					return
				}
				spa(ctx, c)
			})
			logger.Info("Serving SPA static from " + staticDir)
		}
	}

	logger.Info("HTTP server configured at " + addr)
	return h
}
