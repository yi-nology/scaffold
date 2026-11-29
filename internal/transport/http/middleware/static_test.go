package middleware

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSafeJoinBlocksTraversal(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("ok"), 0644); err != nil {
		t.Fatal(err)
	}
	// secret outside root
	outside := filepath.Join(filepath.Dir(root), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(outside)

	// legitimate
	if p, ok := safeJoin(root, "/index.html"); !ok || p == "" {
		t.Fatalf("expected join ok, got %q %v", p, ok)
	}

	// traversal attempts
	for _, attack := range []string{
		"/../secret.txt",
		"/../../etc/passwd",
		"/foo/../../secret.txt",
		string(filepath.Separator) + ".." + string(filepath.Separator) + "secret.txt",
	} {
		if p, ok := safeJoin(root, attack); ok {
			// only allow if still under root
			rel, err := filepath.Rel(root, p)
			if err != nil || strings.HasPrefix(rel, "..") {
				t.Errorf("traversal allowed for %q -> %q", attack, p)
			}
		}
	}
}

func TestSafeJoinIndexFallback(t *testing.T) {
	root := t.TempDir()
	p, ok := safeJoin(root, "/")
	if !ok {
		t.Fatal("root path should map to index.html")
	}
	if filepath.Base(p) != "index.html" {
		t.Errorf("got %s", p)
	}
}
