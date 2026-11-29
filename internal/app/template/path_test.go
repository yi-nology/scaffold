package template

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateLocalPathRejectsOutside(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	writeScaffoldYAML(t, filepath.Join(allowed, "ok-tmpl"))
	writeScaffoldYAML(t, filepath.Join(outside, "evil"))

	s := NewService(t.TempDir(), WithAllowedRoots(allowed))

	if err := s.ValidateLocalPath(filepath.Join(allowed, "ok-tmpl")); err != nil {
		t.Fatalf("allowed path rejected: %v", err)
	}
	if err := s.ValidateLocalPath(filepath.Join(outside, "evil")); err == nil {
		t.Fatal("outside path should be rejected")
	}
	if err := s.AddLocalTemplate("evil", filepath.Join(outside, "evil")); err == nil {
		t.Fatal("AddLocalTemplate outside roots should fail")
	}
	if err := s.AddLocalTemplate("ok", filepath.Join(allowed, "ok-tmpl")); err != nil {
		t.Fatalf("AddLocalTemplate allowed failed: %v", err)
	}
}

func TestReloadLocal(t *testing.T) {
	storage := t.TempDir()
	writeScaffoldYAML(t, filepath.Join(storage, "alpha"))
	s := NewService(t.TempDir(), WithAllowedRoots(storage))
	if err := s.LoadLocalTemplates(storage); err != nil {
		t.Fatal(err)
	}
	// add another after initial load
	writeScaffoldYAML(t, filepath.Join(storage, "beta"))
	added, err := s.ReloadLocal(storage)
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 1 || added[0] != "beta" {
		t.Fatalf("added=%v", added)
	}
	// second reload: no new
	added2, err := s.ReloadLocal(storage)
	if err != nil {
		t.Fatal(err)
	}
	if len(added2) != 0 {
		t.Fatalf("expected no new, got %v", added2)
	}
	_ = os.RemoveAll(storage)
}
