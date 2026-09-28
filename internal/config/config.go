package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// Config 是进程的全部配置。密钥与路径都在这个文件里，不从环境变量拼主配置。
type Config struct {
	Listen             string     `toml:"listen"`
	DataDir            string     `toml:"data_dir"`
	Timezone           string     `toml:"timezone"`
	RateLimitPerMinute int        `toml:"rate_limit_per_minute"`
	AllowedOrigins     []string   `toml:"allowed_origins"`
	Auth               AuthConfig `toml:"auth"`
	Log                LogConfig  `toml:"log"`
}

type AuthConfig struct {
	APIKey string `toml:"api_key"`
}

type LogConfig struct {
	Level  string `toml:"level"`
	Format string `toml:"format"`
}

func Load(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("读取配置 %s: %w", path, err)
	}
	var cfg Config
	if err := toml.Unmarshal(raw, &cfg); err != nil {
		return Config{}, fmt.Errorf("解析配置 %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.Listen) == "" {
		return fmt.Errorf("listen 不能为空")
	}
	if strings.TrimSpace(c.DataDir) == "" {
		return fmt.Errorf("data_dir 不能为空")
	}
	if strings.TrimSpace(c.Timezone) == "" {
		return fmt.Errorf("timezone 不能为空")
	}
	if _, err := time.LoadLocation(c.Timezone); err != nil {
		return fmt.Errorf("timezone 无效: %w", err)
	}
	if c.RateLimitPerMinute < 0 {
		return fmt.Errorf("rate_limit_per_minute 不能为负；0 表示关闭限流")
	}
	key := strings.TrimSpace(c.Auth.APIKey)
	if len(key) < 8 {
		return fmt.Errorf("auth.api_key 至少 8 个字符")
	}
	switch strings.ToLower(c.Log.Level) {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("log.level 必须是 debug、info、warn、error")
	}
	switch strings.ToLower(c.Log.Format) {
	case "json", "text":
	default:
		return fmt.Errorf("log.format 必须是 json 或 text")
	}
	return nil
}

func ApplyTimezone(name string) error {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return err
	}
	time.Local = loc
	return nil
}
