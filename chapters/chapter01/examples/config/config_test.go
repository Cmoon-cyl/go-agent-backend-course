package config

import (
	"errors"
	"testing"
	"time"
)

func TestParseUsesDefaults(t *testing.T) {
	cfg, err := Parse([]byte(`{"name":"agent"}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "agent" {
		t.Fatalf("name 不符合预期: %s", cfg.Name)
	}
	if cfg.Port != 8080 {
		t.Fatalf("期望默认端口 8080，得到 %d", cfg.Port)
	}
	if cfg.Timeout != 3*time.Second {
		t.Fatalf("期望默认超时 3s，得到 %s", cfg.Timeout)
	}
}

func TestParseInvalidPort(t *testing.T) {
	_, err := Parse([]byte(`{"name":"agent","port":70000}`))
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("期望 ErrInvalidConfig，得到 %v", err)
	}
}
