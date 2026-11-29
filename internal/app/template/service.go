package template

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.uber.org/zap"
	"gopkg.in/yaml.v3"

	"scaffold/internal/conf"
	"scaffold/internal/pkg/logger"
	"scaffold/internal/repo/db/dao"
	"scaffold/internal/repo/db/model"
	"scaffold/internal/repo/redis/cache"
)

const ConfigFileName = "scaffold.yaml"

type TemplateSource struct {
	ID         string               `json:"id"`
	Repository string               `json:"repository"`
	LocalPath  string               `json:"local_path"`
	Config     *conf.TemplateConfig `json:"config"`
}

type Service struct {
	gitClient  *GitClient
	templates  map[string]*TemplateSource
	repository dao.TemplateRepository
	cache      *cache.TemplateCache
	dbEnabled  bool
	// allowedRoots 本地路径白名单（storage_path + extra_paths + allowed_dirs）
	allowedRoots []string
}

type ServiceOption func(*Service)

func WithRepository(repo dao.TemplateRepository) ServiceOption {
	return func(s *Service) {
		s.repository = repo
		s.dbEnabled = repo != nil
	}
}

func WithCache(c *cache.TemplateCache) ServiceOption {
	return func(s *Service) {
		s.cache = c
	}
}

func NewService(cacheDir string, opts ...ServiceOption) *Service {
	s := &Service{
		gitClient: NewGitClient(cacheDir),
		templates: make(map[string]*TemplateSource),
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

// WithAllowedRoots 注册本地模板路径白名单（绝对化后存储）。
func WithAllowedRoots(roots ...string) ServiceOption {
	return func(s *Service) {
		for _, r := range roots {
			if r == "" {
				continue
			}
			abs, err := filepath.Abs(r)
			if err != nil {
				continue
			}
			s.allowedRoots = append(s.allowedRoots, abs)
		}
	}
}

// ValidateLocalPath 确保 path 落在允许的根之下（防任意目录读取）。
func (s *Service) ValidateLocalPath(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("path not accessible: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("path is not a directory: %s", abs)
	}
	if _, err := os.Stat(filepath.Join(abs, ConfigFileName)); err != nil {
		return fmt.Errorf("missing %s in %s", ConfigFileName, abs)
	}
	if len(s.allowedRoots) == 0 {
		// 未配置白名单时默认只允许当前工作目录下
		wd, _ := os.Getwd()
		s.allowedRoots = []string{wd}
	}
	for _, root := range s.allowedRoots {
		if isUnder(root, abs) {
			return nil
		}
	}
	return fmt.Errorf("path %s is outside allowed template roots %v", abs, s.allowedRoots)
}

func isUnder(root, path string) bool {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	if root == path {
		return true
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (s *Service) AddTemplate(id, repoURL string) error {
	localPath, err := s.gitClient.Clone(repoURL)
	if err != nil {
		return fmt.Errorf("failed to clone template: %w", err)
	}

	templateConfig, err := s.loadConfig(localPath)
	if err != nil {
		return fmt.Errorf("failed to load template config: %w", err)
	}

	s.templates[id] = &TemplateSource{
		ID:         id,
		Repository: repoURL,
		LocalPath:  localPath,
		Config:     templateConfig,
	}

	if s.dbEnabled {
		if err := s.syncToDB(id, repoURL, localPath, templateConfig); err != nil {
			logger.Warn("Failed to sync template to database",
				zap.String("id", id), zap.Error(err))
		}
	}

	return nil
}

func (s *Service) AddLocalTemplate(id, localPath string) error {
	if err := s.ValidateLocalPath(localPath); err != nil {
		return err
	}
	templateConfig, err := s.loadConfig(localPath)
	if err != nil {
		return fmt.Errorf("failed to load template config: %w", err)
	}

	s.templates[id] = &TemplateSource{
		ID:        id,
		LocalPath: localPath,
		Config:    templateConfig,
	}

	if s.dbEnabled {
		if err := s.syncToDB(id, "", localPath, templateConfig); err != nil {
			logger.Warn("Failed to sync template to database",
				zap.String("id", id), zap.Error(err))
		}
	}

	return nil
}

func (s *Service) AddTemplateWithVersion(id, repoURL, version string) error {
	localPath, err := s.gitClient.CloneWithRef(repoURL, version)
	if err != nil {
		return fmt.Errorf("failed to clone template: %w", err)
	}

	templateConfig, err := s.loadConfig(localPath)
	if err != nil {
		return fmt.Errorf("failed to load template config: %w", err)
	}

	s.templates[id] = &TemplateSource{
		ID:         id,
		Repository: repoURL,
		LocalPath:  localPath,
		Config:     templateConfig,
	}

	if s.dbEnabled {
		if err := s.syncToDB(id, repoURL, localPath, templateConfig); err != nil {
			logger.Warn("Failed to sync template to database",
				zap.String("id", id), zap.Error(err))
		}
	}

	return nil
}

func (s *Service) RefreshTemplateVersion(id, version string) error {
	source, exists := s.templates[id]
	if !exists {
		return fmt.Errorf("template not found: %s", id)
	}

	if source.Repository == "" {
		return fmt.Errorf("template %s is not a remote template", id)
	}

	localPath, err := s.gitClient.CloneWithRef(source.Repository, version)
	if err != nil {
		return fmt.Errorf("failed to clone template version: %w", err)
	}

	templateConfig, err := s.loadConfig(localPath)
	if err != nil {
		return fmt.Errorf("failed to load template config: %w", err)
	}

	source.LocalPath = localPath
	source.Config = templateConfig

	return nil
}

func (s *Service) GetTemplate(id string) (*TemplateSource, error) {
	source, exists := s.templates[id]
	if !exists {
		return nil, fmt.Errorf("template not found: %s", id)
	}
	return source, nil
}

func (s *Service) GetTemplateTags(id string) ([]cache.TagInfo, error) {
	source, exists := s.templates[id]
	if !exists {
		return nil, fmt.Errorf("template not found: %s", id)
	}

	if source.Repository == "" {
		return []cache.TagInfo{}, nil
	}

	// Use cache if available
	if s.cache != nil {
		repoURL := source.Repository
		return s.cache.GetTags(id, func() ([]cache.TagInfo, error) {
			tags, err := s.gitClient.ListTagsWithAnnotations(repoURL)
			if err != nil {
				return nil, err
			}
			result := make([]cache.TagInfo, len(tags))
			for i, t := range tags {
				result[i] = cache.TagInfo{Name: t.Name, Message: t.Message}
			}
			return result, nil
		})
	}

	// Direct fetch without cache
	tags, err := s.gitClient.ListTagsWithAnnotations(source.Repository)
	if err != nil {
		return nil, err
	}
	result := make([]cache.TagInfo, len(tags))
	for i, t := range tags {
		result[i] = cache.TagInfo{Name: t.Name, Message: t.Message}
	}
	return result, nil
}

func (s *Service) DeleteTemplate(id string) error {
	delete(s.templates, id)

	if s.dbEnabled && s.repository != nil {
		ctx := context.Background()
		if err := s.repository.Delete(ctx, id); err != nil {
			logger.Warn("Failed to delete template from database",
				zap.String("id", id), zap.Error(err))
		}
	}

	if s.cache != nil {
		s.cache.ClearTemplate(id)
	}

	return nil
}

func (s *Service) ListTemplates() []conf.TemplateMeta {
	var result []conf.TemplateMeta
	for id, source := range s.templates {
		meta := conf.TemplateMeta{
			ID:          id,
			Name:        source.Config.Name,
			Description: source.Config.Description,
			Author:      source.Config.Author,
			Tags:        source.Config.Tags,
			Repository:  source.Repository,
			Version:     source.Config.Version,
			Homepage:    source.Config.Homepage,
			License:     source.Config.License,
			Keywords:    source.Config.Keywords,
			Local:       source.Repository == "",
		}
		result = append(result, meta)
	}
	// 稳定排序：ID 升序（map 迭代无序，避免列表抖动）
	sort.Slice(result, func(i, j int) bool {
		if result[i].ID == result[j].ID {
			return result[i].Name < result[j].Name
		}
		return result[i].ID < result[j].ID
	})
	return result
}

// ReloadLocal 重新扫描本地模板（保留远程/DB 已有 id，不覆盖）。
func (s *Service) ReloadLocal(storagePath string, extraPaths ...string) ([]string, error) {
	before := make(map[string]bool, len(s.templates))
	for id := range s.templates {
		before[id] = true
	}
	if err := s.LoadLocalTemplates(storagePath, extraPaths...); err != nil {
		return nil, err
	}
	var added []string
	for id := range s.templates {
		if !before[id] {
			added = append(added, id)
		}
	}
	sort.Strings(added)
	return added, nil
}

// LoadLocalTemplates 扫描目录中含 scaffold.yaml 的模板根：
//   - storagePath 自身含 scaffold.yaml → id = 目录 base name
//   - 递归子目录（深度 ≤ maxDepth）中含 scaffold.yaml → id = 该目录 base name
//   - extraPaths 同样递归扫描
//
// 已注册同 id 时不覆盖（DB/远程优先）。
func (s *Service) LoadLocalTemplates(storagePath string, extraPaths ...string) error {
	var firstErr error
	seen := map[string]bool{}

	// 扫描根自动加入白名单
	WithAllowedRoots(append([]string{storagePath}, extraPaths...)...)(s)

	scanRoot := func(root string) {
		if root == "" {
			return
		}
		abs, err := filepath.Abs(root)
		if err != nil {
			return
		}
		info, err := os.Stat(abs)
		if err != nil || !info.IsDir() {
			return
		}

		const maxDepth = 4
		var walk func(dir string, depth int)
		walk = func(dir string, depth int) {
			if depth > maxDepth {
				return
			}
			// 根/子目录自身是模板
			if _, err := os.Stat(filepath.Join(dir, ConfigFileName)); err == nil {
				id := filepath.Base(dir)
				// 避免 storage 根目录 base 名过于泛化时仍可用
				if id == "." || id == "/" || id == "" {
					id = filepath.Base(abs)
				}
				if !seen[id] {
					if err := s.tryAddLocal(id, dir); err != nil {
						if firstErr == nil {
							firstErr = err
						}
					} else {
						seen[id] = true
					}
				}
				// 模板根不再向下扫（避免嵌套误注册）
				return
			}

			entries, err := os.ReadDir(dir)
			if err != nil {
				return
			}
			for _, e := range entries {
				if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
					continue
				}
				// 跳过明显的依赖/产物目录
				switch e.Name() {
				case "node_modules", "vendor", "bin", "dist", "cache", "data", ".git":
					continue
				}
				walk(filepath.Join(dir, e.Name()), depth+1)
			}
		}
		walk(abs, 0)
	}

	scanRoot(storagePath)
	for _, p := range extraPaths {
		scanRoot(p)
	}
	return firstErr
}

func (s *Service) tryAddLocal(id, path string) error {
	if _, exists := s.templates[id]; exists {
		return nil
	}
	// 扫描路径同样走白名单（storage/extra 已在 roots 内）
	if err := s.ValidateLocalPath(path); err != nil {
		// 扫描时 roots 可能尚未包含 storage——若 path 在 roots 外但来自
		// LoadLocalTemplates 的 root 参数，由 LoadLocalTemplates 先登记 roots。
		return err
	}
	return s.AddLocalTemplate(id, path)
}

func (s *Service) LoadFromDatabase() error {
	if !s.dbEnabled || s.repository == nil {
		return nil
	}

	ctx := context.Background()
	models, err := s.repository.List(ctx)
	if err != nil {
		return fmt.Errorf("failed to load templates from database: %w", err)
	}

	for _, m := range models {
		if m.LocalPath == "" {
			logger.Warn("Template has no local path, skipping", zap.String("id", m.ID))
			continue
		}

		if _, err := os.Stat(m.LocalPath); os.IsNotExist(err) {
			logger.Warn("Template local path not exists, skipping",
				zap.String("id", m.ID), zap.String("path", m.LocalPath))
			continue
		}

		templateConfig, err := s.loadConfig(m.LocalPath)
		if err != nil {
			logger.Warn("Failed to load config for template, skipping",
				zap.String("id", m.ID), zap.Error(err))
			continue
		}

		s.templates[m.ID] = &TemplateSource{
			ID:         m.ID,
			Repository: m.Repository,
			LocalPath:  m.LocalPath,
			Config:     templateConfig,
		}

		logger.Info("Loaded template from database", zap.String("id", m.ID))
	}

	return nil
}

func (s *Service) GetGitClient() *GitClient {
	return s.gitClient
}

func (s *Service) syncToDB(id, repoURL, localPath string, cfg *conf.TemplateConfig) error {
	if s.repository == nil {
		return nil
	}

	ctx := context.Background()
	m := &model.TemplateModel{
		ID:          id,
		Name:        cfg.Name,
		Description: cfg.Description,
		Author:      cfg.Author,
		Version:     cfg.Version,
		Repository:  repoURL,
		LocalPath:   localPath,
		Tags:        cfg.Tags,
		// 新增字段同步
		Homepage:    cfg.Homepage,
		Bugs:        cfg.Bugs,
		License:     cfg.License,
		Keywords:    cfg.Keywords,
	}

	exists, err := s.repository.Exists(ctx, id)
	if err != nil {
		return err
	}

	if exists {
		return s.repository.Update(ctx, m)
	}
	return s.repository.Create(ctx, m)
}

func (s *Service) loadConfig(templatePath string) (*conf.TemplateConfig, error) {
	configPath := filepath.Join(templatePath, ConfigFileName)
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var templateConfig conf.TemplateConfig
	if err := yaml.Unmarshal(data, &templateConfig); err != nil {
		return nil, err
	}

	if len(templateConfig.Ignore) == 0 {
		templateConfig.Ignore = []string{".git", "scaffold.yaml"}
	}

	return &templateConfig, nil
}
