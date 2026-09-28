package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRejectsShortAPIKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	body := []byte(`
listen = "127.0.0.1:8080"
data_dir = "./data"
timezone = "Asia/Shanghai"
rate_limit_per_minute = 10
allowed_origins = []

[auth]
api_key = "short"

[log]
level = "info"
format = "json"
`)
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("短 API Key 应拒绝")
	}
}

func TestLoadExampleShape(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	body := []byte(`
listen = "127.0.0.1:8080"
data_dir = "./data"
timezone = "Asia/Shanghai"
rate_limit_per_minute = 0
allowed_origins = ["http://127.0.0.1:3000"]

[auth]
api_key = "local-dev-key"

[log]
level = "debug"
format = "text"
`)
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Auth.APIKey != "local-dev-key" || cfg.Listen != "127.0.0.1:8080" {
		t.Fatalf("配置解析不符: %+v", cfg)
	}
	if err := ApplyTimezone(cfg.Timezone); err != nil {
		t.Fatal(err)
	}
}
