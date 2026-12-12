package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	AuthMode              string  `json:"auth_mode"`
	AuthorizationKey      string  `json:"authorization_key"`
	Scope                 string  `json:"scope"`
	Model                 string  `json:"model"`
	Temperature           float64 `json:"temperature"`
	SystemPrompt          string  `json:"system_prompt"`
	RequestTimeoutSeconds int     `json:"request_timeout_seconds"`
	MaxHistoryTurns       int     `json:"max_history_turns"`
	Theme                 string  `json:"theme"`
	OutputMode            string  `json:"output_mode"`
	HistoryMode           string  `json:"history_mode"`
	ConfigPath            string  `json:"-"`
	ShowResponseTime      *bool   `json:"show_response_time"`
	CredentialsPath       string  `json:"-"`
}

func (c Config) ShowResponseTimeEnabled() bool {
	return c.ShowResponseTime == nil || *c.ShowResponseTime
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
		AuthMode:              "plain",
		Scope:                 "GIGACHAT_API_PERS",
		Model:                 "GigaChat-3-Ultra",
		Temperature:           0.5,
		RequestTimeoutSeconds: 120,
		MaxHistoryTurns:       20,
		Theme:                 "dark",
		OutputMode:            "markdown",
		HistoryMode:           "off",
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

	cfg.CredentialsPath = filepath.Join(
		filepath.Dir(path),
		"credentials.enc",
	)

	switch cfg.AuthMode {
	case "plain":
		if cfg.AuthorizationKey == "" {
			return Config{}, fmt.Errorf(
				"authorization_key не указан",
			)
		}

	case "encrypted", "prompt":
		if cfg.AuthorizationKey != "" {
			return Config{}, fmt.Errorf(
				"удалите открытый ключ из config.json",
			)
		}

	default:
		return Config{}, fmt.Errorf(
			"auth_mode должен быть plain, prompt или encrypted",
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

	switch cfg.HistoryMode {
	case "off", "plain", "encrypted":
	default:
		return Config{}, fmt.Errorf(
			"history_mode должен быть off, plain или encrypted",
		)
	}

	absolutePath, err := filepath.Abs(path)

	if err != nil {
		return Config{}, err
	}

	cfg.ConfigPath = absolutePath

	return cfg, nil
}
