package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	App *AppConfig
}

type AppConfig struct {
	Watch bool
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	return Parse(string(data))
}

func Parse(raw string) (Config, error) {
	cfg := Config{}
	var inApp bool
	var sawApp bool

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			switch strings.TrimSpace(line[1 : len(line)-1]) {
			case "app":
				inApp = true
				sawApp = true
				cfg.App = &AppConfig{}
			default:
				inApp = false
			}
			continue
		}
		if !inApp {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return Config{}, fmt.Errorf("invalid config line: %q", line)
		}

		switch strings.TrimSpace(key) {
		case "watch":
			parsed, err := parseBool(strings.TrimSpace(value))
			if err != nil {
				return Config{}, err
			}
			cfg.App.Watch = parsed
		default:
			return Config{}, fmt.Errorf("unknown app key: %s", strings.TrimSpace(key))
		}
	}

	if !sawApp {
		return Config{}, errors.New("missing [app] section")
	}

	return Validate(cfg)
}

func Validate(cfg Config) (Config, error) {
	if !hasApp(cfg) {
		return Config{}, errors.New("missing app configuration")
	}
	return cfg, nil
}

func hasApp(cfg Config) bool {
	return cfg.App != nil
}

func parseBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean value: %s", raw)
	}
}
