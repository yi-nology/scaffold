package handler

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"

	appcontainer "scaffold/internal/app"
	"scaffold/internal/conf"
	"scaffold/internal/pkg/resp"
)

// ReloadTemplates 重新扫描本地模板（storage_path + extra_paths）。
// POST /api/templates/reload
func ReloadTemplates(ctx context.Context, c *app.RequestContext) {
	container := appcontainer.Container
	if container == nil || container.TemplateService == nil {
		resp.InternalError(c, "service not initialized")
		return
	}
	cfg := conf.GlobalConfig
	if cfg == nil {
		resp.InternalError(c, "config not initialized")
		return
	}

	added, err := container.TemplateService.ReloadLocal(
		cfg.Template.StoragePath,
		cfg.Template.ExtraPaths...,
	)
	if err != nil {
		resp.InternalError(c, "reload failed: "+err.Error())
		return
	}

	c.JSON(consts.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "ok",
		"data": map[string]interface{}{
			"added":        added,
			"added_count":  len(added),
			"total":        len(container.TemplateService.ListTemplates()),
			"storage_path": cfg.Template.StoragePath,
			"extra_paths":  cfg.Template.ExtraPaths,
		},
	})
}
