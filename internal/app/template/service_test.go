package template

import (
	"os"
	"path/filepath"
	"testing"

	"scaffold/internal/conf"
)

func writeScaffoldYAML(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	content := "name: \"" + filepath.Base(dir) + "\"\nversion: \"1.0.0\"\ndescription: test\n"
	if err := os.WriteFile(filepath.Join(dir, ConfigFileName), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadLocalTemplates(t *testing.T) {
	storage := t.TempDir()
	writeScaffoldYAML(t, filepath.Join(storage, "web"))
	// 两层深：templates/example/api/scaffold.yaml
	writeScaffoldYAML(t, filepath.Join(storage, "example", "api"))
	// 非模板目录应被跳过
	if err := os.MkdirAll(filepath.Join(storage, "not-a-template"), 0755); err != nil {
		t.Fatal(err)
	}

	extra := t.TempDir()
	writeScaffoldYAML(t, filepath.Join(extra, "cloudwego"))

	s := NewService(t.TempDir(), WithAllowedRoots(storage, extra))
	if err := s.LoadLocalTemplates(storage, extra); err != nil {
		t.Fatalf("LoadLocalTemplates: %v", err)
	}

	list := s.ListTemplates()
	ids := map[string]bool{}
	for _, m := range list {
		ids[m.ID] = true
		if !m.Local {
			t.Errorf("template %s should be local", m.ID)
		}
	}
	for _, want := range []string{"web", "api", "cloudwego"} {
		if !ids[want] {
			t.Errorf("missing template %s, got %v", want, ids)
		}
	}

	// 排序稳定：再次 list 应与首次顺序一致
	list2 := s.ListTemplates()
	if len(list) != len(list2) {
		t.Fatalf("length mismatch")
	}
	for i := range list {
		if list[i].ID != list2[i].ID {
			t.Fatalf("unstable order: %v vs %v", list, list2)
		}
	}

	// 已存在 id 不覆盖
	writeScaffoldYAML(t, filepath.Join(storage, "web"))
	if err := s.LoadLocalTemplates(storage); err != nil {
		t.Fatal(err)
	}
	src, err := s.GetTemplate("web")
	if err != nil {
		t.Fatal(err)
	}
	if src.Config.Name != "web" {
		t.Errorf("overwrite existing: %s", src.Config.Name)
	}
}

func TestLoadConfigIgnoreDefault(t *testing.T) {
	dir := t.TempDir()
	writeScaffoldYAML(t, dir)
	s := NewService(t.TempDir(), WithAllowedRoots(dir))
	if err := s.AddLocalTemplate("t1", dir); err != nil {
		t.Fatal(err)
	}
	src, _ := s.GetTemplate("t1")
	if len(src.Config.Ignore) == 0 {
		t.Fatal("expected default ignore")
	}
	var hasGit bool
	for _, ig := range src.Config.Ignore {
		if ig == ".git" {
			hasGit = true
		}
	}
	if !hasGit {
		t.Errorf("default ignore missing .git: %v", src.Config.Ignore)
	}
	_ = conf.TemplateConfig{}
}
