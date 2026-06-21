package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

var ErrInvalidConfig = errors.New("invalid config")

// Config 展示后端服务常见配置形态。
//
// 本章只用标准库 JSON。后续章节会引入更完整的配置分层方式。
type Config struct {
	Name       string        `json:"name"`
	Port       int           `json:"port"`
	Timeout    time.Duration `json:"-"`
	TimeoutRaw string        `json:"timeout"`
	Debug      bool          `json:"debug"`
}

// Default 返回一份可工作的默认配置。
func Default() Config {
	return Config{
		Name:    "go-agent-service",
		Port:    8080,
		Timeout: 3 * time.Second,
	}
}

// LoadFile 从 JSON 文件加载配置，应用默认值并做校验。
func LoadFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("读取配置文件 %s: %w", path, err)
	}
	return Parse(data)
}

// Parse 从 JSON bytes 解析配置。
func Parse(data []byte) (Config, error) {
	cfg := Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("解析 JSON 配置: %w", err)
	}

	if cfg.TimeoutRaw != "" {
		timeout, err := time.ParseDuration(cfg.TimeoutRaw)
		if err != nil {
			return Config{}, fmt.Errorf("%w: timeout 格式错误: %v", ErrInvalidConfig, err)
		}
		cfg.Timeout = timeout
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate 校验配置是否合法。
func (c Config) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("%w: name 不能为空", ErrInvalidConfig)
	}
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("%w: port 必须在 1 到 65535 之间", ErrInvalidConfig)
	}
	if c.Timeout <= 0 {
		return fmt.Errorf("%w: timeout 必须大于 0", ErrInvalidConfig)
	}
	return nil
}
