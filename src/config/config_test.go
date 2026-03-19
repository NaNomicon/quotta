package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_ParsesAppWatchFlag(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "quotta.toml")
	content := []byte("[app]\nwatch = true\n")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if !cfg.App.Watch {
		t.Fatalf("cfg.App.Watch = %v, want true", cfg.App.Watch)
	}
}

func TestValidate_RejectsMissingAppSection(t *testing.T) {
	_, err := Validate(Config{})
	if err == nil {
		t.Fatal("Validate() error = nil, want non-nil")
	}
}
