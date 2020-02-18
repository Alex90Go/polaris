// Package config loads JSON/YAML service config with defaults.
package config

import (
    "encoding/json"
    "fmt"
    "os"
)

// Config is the standard service settings block.
type Config struct {
    Name     string `json:"name"`
    Addr     string `json:"addr"`
    LogLevel string `json:"log_level"`
    Workers  int    `json:"workers"`
}

// Load reads path (JSON) and fills defaults for missing fields.
// Missing file is an error: a service should fail fast, not
// silently run with wrong settings.
func Load(path string) (Config, error) {
    b, err := os.ReadFile(path)
    if err != nil {
        return Config{}, fmt.Errorf("config: %w", err)
    }
    var c Config
    if err := json.Unmarshal(b, &c); err != nil {
        return Config{}, fmt.Errorf("config: bad json: %w", err)
    }
    if c.Addr == "" {
        c.Addr = ":8080"
    }
    if c.LogLevel == "" {
        c.LogLevel = "info"
    }
    if c.Workers == 0 {
        c.Workers = 4
    }
    return c, nil
}
