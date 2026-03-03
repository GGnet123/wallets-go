package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Config ServerConfig `json:"config"`
	Gates  []Gate       `json:"gates"`
}

type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

func (s ServerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

type Gate struct {
	Name     string `json:"name"`
	Mnemonic string `json:"mnemonic"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if len(cfg.Gates) == 0 {
		return nil, fmt.Errorf("config has no gates")
	}
	return &cfg, nil
}