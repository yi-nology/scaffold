package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scaffold/internal/conf"
)

func testConfig() *conf.TemplateConfig {
	return &conf.TemplateConfig{
		Name: "test",
		Variables: []conf.Variable{
			{Name: "project_name", Type: conf.VariableTypeString, Required: true, Default: "demo"},
			{Name: "css_framework", Type: conf.VariableTypeEnum, Options: []string{"tailwind", "none"}, Default: "tailwind"},
			{Name: "port", Type: conf.VariableTypeNumber, Default: "8080"},
		},
		Files: []conf.FileMapping{
			{Source: "template", Target: "{{.project_name}}/", Template: true},
		},
		Ignore: []string{"*.tmp"},
	}
}

func writeTemplateTree(t *testing.T, root string) {
	t.Helper()
	mustMkdir := func(p string) {
		if err := os.MkdirAll(p, 0755); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite := func(p, content string) {
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	mustMkdir(root)
	mustWrite(filepath.Join(root, "scaffold.yaml"), "name: test\n")
	mustWrite(filepath.Join(root, "template/main.go"), "package main\n// {{.project_name}}\n")
	mustWrite(filepath.Join(root, "template/readme.md"), "# {{.project_name}}\nport={{.port}}\n")
	mustWrite(filepath.Join(root, "template/skip.tmp"), "should-skip\n")
	mustWrite(filepath.Join(root, "template/logo.png"), string([]byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01, 0x02}))
	mustWrite(filepath.Join(root, "template/node_modules/pkg/index.js"), "ignored\n")
}

func TestGenerateRendersAndSkips(t *testing.T) {
	root := t.TempDir()
	writeTemplateTree(t, root)

	g := NewGenerator(root, testConfig(), WithVariables(map[string]interface{}{
		"project_name": "my-app",
		"port":         "9090",
	}))

	files, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	// 渲染
	goSrc, ok := files["my-app/main.go"]
	if !ok {
		t.Fatalf("missing my-app/main.go, got keys %v", keys(files))
	}
	if !strings.Contains(string(goSrc), "my-app") {
		t.Errorf("main.go not rendered: %s", goSrc)
	}

	readme, ok := files["my-app/readme.md"]
	if !ok {
		t.Fatalf("missing readme.md")
	}
	if !strings.Contains(string(readme), "port=9090") {
		t.Errorf("port not rendered: %s", readme)
	}

	// ignore *.tmp + default node_modules
	if _, ok := files["my-app/skip.tmp"]; ok {
		t.Error("skip.tmp should be ignored")
	}
	for k := range files {
		if strings.Contains(k, "node_modules") {
			t.Errorf("node_modules should be ignored: %s", k)
		}
	}

	// 二进制不渲染、原样保留
	png, ok := files["my-app/logo.png"]
	if !ok {
		t.Fatal("missing logo.png")
	}
	if len(png) == 0 || png[0] != 0x89 {
		t.Errorf("png corrupted: %v", png)
	}
}

func TestValidateRequiredAndEnum(t *testing.T) {
	root := t.TempDir()
	writeTemplateTree(t, root)

	// missing required
	g := NewGenerator(root, testConfig(), WithVariables(map[string]interface{}{
		"project_name": "",
	}))
	if err := g.Validate(); err == nil {
		t.Fatal("expected required error")
	}

	// bad enum
	g = NewGenerator(root, testConfig(), WithVariables(map[string]interface{}{
		"project_name":  "x",
		"css_framework": "bootstrap",
	}))
	if err := g.Validate(); err == nil || !strings.Contains(err.Error(), "css_framework") {
		t.Fatalf("expected enum error, got %v", err)
	}

	// bad number
	g = NewGenerator(root, testConfig(), WithVariables(map[string]interface{}{
		"project_name": "x",
		"port":         "abc",
	}))
	if err := g.Validate(); err == nil || !strings.Contains(err.Error(), "port") {
		t.Fatalf("expected number error, got %v", err)
	}

	// ok
	g = NewGenerator(root, testConfig(), WithVariables(map[string]interface{}{
		"project_name":  "x",
		"css_framework": "none",
		"port":          8080,
	}))
	if err := g.Validate(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestGenerateToDirectory(t *testing.T) {
	root := t.TempDir()
	out := t.TempDir()
	writeTemplateTree(t, root)

	g := NewGenerator(root, testConfig(), WithVariables(map[string]interface{}{
		"project_name": "out-app",
	}))
	if err := g.GenerateToDirectory(out); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(out, "out-app", "main.go")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("expected file: %v", err)
	}
}

func keys(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
