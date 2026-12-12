package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	AuthorizationKey      string  `json:"authorization_key"`
	Scope                 string  `json:"scope"`
	Model                 string  `json:"model"`
	Temperature           float64 `json:"temperature"`
	SystemPrompt          string  `json:"system_prompt"`
	RequestTimeoutSeconds int     `json:"request_timeout_seconds"`
	MaxHistoryTurns       int     `json:"max_history_turns"`
	Theme                 string  `json:"theme"`
	OutputMode            string  `json:"output_mode"`
}

func Load(path string) (Config, error) {
	if path == "" {
		executable, err := os.Executable()

		if err != nil {
			return Config{}, err
		}

		path = filepath.Join(
			filepath.Dir(executable),
			"config.json",
		)
	}

	data, err := os.ReadFile(path)

	if err != nil {
		return Config{}, fmt.Errorf(
			"не удалось открыть конфиг %q: %w",
			path,
			err,
		)
	}

	cfg := Config{
		Scope:                 "GIGACHAT_API_PERS",
		Model:                 "GigaChat-3-Ultra",
		Temperature:           0.5,
		RequestTimeoutSeconds: 120,
		MaxHistoryTurns:       20,
		Theme:                 "dark",
		OutputMode:            "markdown",
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf(
			"ошибка формата конфигурации: %w",
			err,
		)
	}

	cfg.AuthorizationKey = strings.TrimSpace(
		cfg.AuthorizationKey,
	)

	if cfg.AuthorizationKey == "" {
		return Config{}, fmt.Errorf(
			"authorization_key не указан",
		)
	}

	if strings.TrimSpace(cfg.Model) == "" {
		return Config{}, fmt.Errorf("model не указана")
	}

	if cfg.Temperature < 0 || cfg.Temperature > 1 {
		return Config{}, fmt.Errorf(
			"temperature должна быть от 0 до 1",
		)
	}

	if cfg.RequestTimeoutSeconds <= 0 ||
		cfg.RequestTimeoutSeconds > 600 {
		return Config{}, fmt.Errorf(
			"request_timeout_seconds должен быть от 1 до 600",
		)
	}

	if cfg.MaxHistoryTurns < 1 ||
		cfg.MaxHistoryTurns > 100 {
		return Config{}, fmt.Errorf(
			"max_history_turns должен быть от 1 до 100",
		)
	}

	switch cfg.Theme {
	case "dark", "light", "ascii":
	default:
		return Config{}, fmt.Errorf(
			"неизвестная тема оформления",
		)
	}

	switch cfg.OutputMode {
	case "live", "markdown":
	default:
		return Config{}, fmt.Errorf(
			"output_mode должен быть live или markdown",
		)
	}

	return cfg, nil
}
