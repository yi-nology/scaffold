package hooks

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"scaffold/internal/conf"
)

func TestProjectRoot(t *testing.T) {
	out := t.TempDir()
	if got := ProjectRoot(out, map[string]any{}); got != out {
		t.Errorf("want out, got %s", got)
	}
	proj := filepath.Join(out, "demo")
	if err := os.MkdirAll(proj, 0755); err != nil {
		t.Fatal(err)
	}
	if got := ProjectRoot(out, map[string]any{"project_name": "demo"}); got != proj {
		t.Errorf("want %s, got %s", proj, got)
	}
}

func TestRunPostExplicitCommand(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "hook-ok")
	err := RunPost(dir, conf.Hook{Post: "echo hi > hook-ok"}, Options{Timeout: 30 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("marker missing: %v", err)
	}
}

func TestRunPostAutoGoTidySkipsWithoutGomod(t *testing.T) {
	dir := t.TempDir()
	if err := RunPost(dir, conf.Hook{}, Options{AutoGoTidy: true, Timeout: time.Second}); err != nil {
		t.Fatalf("expected skip, got %v", err)
	}
}

func TestRunPostFailsOnNonZero(t *testing.T) {
	dir := t.TempDir()
	if err := RunPost(dir, conf.Hook{Post: "false"}, Options{Timeout: 10 * time.Second}); err == nil {
		t.Fatal("expected error")
	}
}

func TestRunPostSkipsEmpty(t *testing.T) {
	dir := t.TempDir()
	if err := RunPost(dir, conf.Hook{}, Options{Timeout: time.Second}); err != nil {
		t.Fatal(err)
	}
}
