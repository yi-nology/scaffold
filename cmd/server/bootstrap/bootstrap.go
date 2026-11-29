// Package bootstrap 组装 oekit 生命周期与 Hertz 服务（深度 oekit 接入）。
package bootstrap

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	oekibootstrap "github.com/oekit/bootstrap"
	oekithz "github.com/oekit/hertz"
	"github.com/oekit/hertz/health"
	"github.com/oekit/hertz/hertzotel"
	hzmetrics "github.com/oekit/hertz/metrics"
	"github.com/oekit/logx"
	ekitmetrics "github.com/oekit/metrics"
	mw "github.com/oekit/middleware"
	"github.com/oekit/tracing"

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

// Run 启动服务：oekit bootstrap 组合根 + Hertz RunServer（阻塞至关停）。
func Run() error {
	if err := conf.Init(); err != nil {
		return fmt.Errorf("init config: %w", err)
	}
	cfg := conf.GlobalConfig

	log := logger.Init(cfg.App.Name)
	hlog.SetSilentMode(true)
	hlog.SetLogger(oekithz.NewLogger(log))
	ekitmetrics.Init(cfg.App.Name)

	// tracing：TRACING_ENDPOINT 空 = 本地 provider 不联网
	traceProv, err := tracing.Init(tracing.Config{
		ServiceName:    cfg.App.Name,
		Endpoint:       os.Getenv("TRACING_ENDPOINT"),
		Protocol:       envOr("TRACING_PROTOCOL", "grpc"),
		Insecure:       envBoolOr("TRACING_INSECURE", true),
		SampleRate:     1,
		DisableMetrics: true,
	})
	if err != nil {
		return fmt.Errorf("tracing init: %w", err)
	}

	b, err := oekibootstrap.New(
		oekibootstrap.WithServiceName(cfg.App.Name),
		oekibootstrap.WithShutdownTimeout(cfg.ShutdownTimeout()),
	)
	if err != nil {
		return fmt.Errorf("bootstrap new: %w", err)
	}

	return b.Run(func(lc *oekibootstrap.App) error {
		lc.AddResourceTimeout("tracing", 5*time.Second, func(ctx context.Context) error {
			return traceProv.Shutdown(ctx)
		})

		// 数据层
		if cfg.Database.Enable {
			if err := db.Init(&cfg.Database); err != nil {
				log.Warn("database init failed, running without persistence", logx.ErrKey, err)
			} else {
				if err := db.AutoMigrate(&model.TemplateModel{}); err != nil {
					return fmt.Errorf("auto migrate: %w", err)
				}
				sqlDB, err := db.GetDB().DB()
				if err == nil {
					lc.AddResourceTimeout("database", 5*time.Second, func(ctx context.Context) error {
						return sqlDB.Close()
					})
				}
				log.Info("database connected", "driver", cfg.Database.Driver)
			}
		}

		if cfg.Redis.Enable {
			if err := redisclient.Init(&cfg.Redis); err != nil {
				log.Warn("redis init failed, running without redis cache", logx.ErrKey, err)
			} else {
				rdb := redisclient.GetClient()
				lc.AddResourceTimeout("redis", 5*time.Second, func(ctx context.Context) error {
					return rdb.Close(ctx)
				})
				log.Info("redis connected", "addr", cfg.Redis.Addr())
			}
		}

		initServices(cfg)

		// HTTP
		addr := cfg.GetServerAddr()
		htrace := hertzotel.NewServerTracing()
		h := server.New(
			server.WithHostPorts(addr),
			server.WithExitWaitTime(cfg.ShutdownTimeout()),
			htrace.Option,
		)

		skip := []string{"/healthz", "/health", "/ping", "/buildVersion", "/metrics"}
		h.Use(htrace.Middleware)
		h.Use(mw.DefaultMiddleware(mw.StackConfig{
			SkipPaths:           skip,
			DisableResponseWrap: true, // resp 信封自管
		})...)
		h.Use(mw.NewPrometheusMetrics(mw.PrometheusConfig{
			Namespace:   "scaffold_http",
			ServiceName: cfg.App.Name,
			SkipPaths:   []string{"/metrics"},
			Registry:    ekitmetrics.Registry,
		}).Middleware())
		h.Use(middleware.CORS())

		genrouter.GeneratedRegister(h)

		// reload（IDL 外）
		reloadH := []app.HandlerFunc{handler.ReloadTemplates}
		if cfg.HasAccessKey() {
			reloadH = []app.HandlerFunc{middleware.Auth(cfg.Security.AccessKey), handler.ReloadTemplates}
		}
		h.POST("/api/templates/reload", reloadH...)

		// 健康 + 指标（oekit health：/ping /health /buildVersion）
		healthOpts := []health.HealthOption{}
		if db.DB != nil {
			if sqlDB, err := db.GetDB().DB(); err == nil {
				healthOpts = append(healthOpts, health.WithCheckers(health.NamedDBChecker("database", sqlDB)))
			}
		}
		health.RegisterHealthRoutes(h, healthOpts...)
		h.GET("/metrics", hzmetrics.MetricsHandler())

		// SPA NoRoute
		staticDir := os.Getenv("STATIC_DIR")
		if staticDir == "" {
			staticDir = "web/dist"
		}
		if fi, err := os.Stat(staticDir); err == nil && fi.IsDir() {
			if _, err := os.Stat(filepath.Join(staticDir, "index.html")); err == nil {
				spa := middleware.SPAFallback(staticDir)
				h.NoRoute(func(ctx context.Context, c *app.RequestContext) {
					path := string(c.Request.URI().Path())
					if strings.HasPrefix(path, "/api/") {
						c.JSON(consts.StatusNotFound, map[string]interface{}{
							"code": 1004, "message": "not found",
						})
						return
					}
					spa(ctx, c)
				})
				log.Info("serving SPA static", "dir", staticDir)
			}
		}

		oekithz.RunServer(lc, "hertz", h, oekithz.WithOnReady(func(ctx context.Context) {
			lc.Ready()
			log.Info("server ready", "addr", addr)
		}))

		log.Info("server starting", "addr", addr, "service", cfg.App.Name)
		<-lc.Context().Done()
		log.Info("server stopped")
		return nil
	})
}

func initServices(cfg *conf.Config) {
	tmplOpts := []tmplservice.ServiceOption{}
	if db.DB != nil {
		tmplOpts = append(tmplOpts, tmplservice.WithRepository(dao.NewGormTemplateRepository(db.DB)))
	}
	templateCache := cache.NewTemplateCache(cfg.Server.CacheDir, cfg.Redis.Enable && redisclient.Enabled())
	tmplOpts = append(tmplOpts, tmplservice.WithCache(templateCache))

	roots := append([]string{cfg.Template.StoragePath}, cfg.Template.ExtraPaths...)
	roots = append(roots, cfg.Template.AllowedDirs...)
	tmplOpts = append(tmplOpts, tmplservice.WithAllowedRoots(roots...))

	tmplSvc := tmplservice.NewService(cfg.Server.CacheDir, tmplOpts...)
	if err := tmplSvc.LoadFromDatabase(); err != nil {
		logger.Warn("failed to load templates from database", logx.ErrKey, err)
	}
	if err := tmplSvc.LoadLocalTemplates(cfg.Template.StoragePath, cfg.Template.ExtraPaths...); err != nil {
		logger.Warn("failed to load local templates", logx.ErrKey, err)
	}
	logger.Info("local template scan done",
		"storage_path", cfg.Template.StoragePath,
		"extra_paths", cfg.Template.ExtraPaths,
		"count", len(tmplSvc.ListTemplates()))

	appcontainer.Container = &appcontainer.ServiceContainer{
		TemplateService: tmplSvc,
		TaskService:     taskservice.NewService(),
	}
	logger.Info("services initialized")
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envBoolOr(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v == "true" || v == "1" || v == "yes"
}
