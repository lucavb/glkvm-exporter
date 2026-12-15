package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPasswordFileOverridesInline(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "password")
	if err := os.WriteFile(path, []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GLKVM_URL", "https://kvm.test")
	t.Setenv("GLKVM_PASSWORD", "inline-should-lose")
	t.Setenv("GLKVM_PASSWORD_FILE", path)

	// config.Load reads os.Args; simulate flags via env-only path by re-parsing
	// through the same validation path used in production.
	prev := os.Args
	os.Args = []string{"glkvm-exporter"}
	t.Cleanup(func() { os.Args = prev })

	cfg := Load()
	if cfg.KVMPassword != "from-file" {
		t.Fatalf("password = %q, want from-file", cfg.KVMPassword)
	}
}