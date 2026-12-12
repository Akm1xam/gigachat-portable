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
	MaxTokens             int     `json:"max_tokens"`
	ContextBudgetTokens   int     `json:"context_budget_tokens"`
	ShowTokenUsage        bool    `json:"show_token_usage"`
	TokenCountMode        string  `json:"token_count_mode"`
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

	if os.IsNotExist(err) {
		data = []byte("{}")
	} else if err != nil {
		return Config{}, fmt.Errorf(
			"не удалось открыть конфиг %q: %w",
			path,
			err,
		)
	}

	cfg := Config{
		AuthMode:              "plain",
		Scope:                 "GIGACHAT_API_PERS",
		Model:                 "GigaChat-2",
		Temperature:           0.5,
		SystemPrompt:          "Ты полезный ИИ-ассистент. Отвечай ясно и структурированно. Используй Markdown.",
		RequestTimeoutSeconds: 120,
		MaxHistoryTurns:       20,
		Theme:                 "dark",
		OutputMode:            "markdown",
		HistoryMode:           "off",
		MaxTokens:             2048,
		ContextBudgetTokens:   16000,
		ShowTokenUsage:        true,
		TokenCountMode:        "api",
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
		// Пустой ключ допустим при первом запуске.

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

	if cfg.MaxTokens < 1 || cfg.MaxTokens > 16384 {
		return Config{}, fmt.Errorf(
			"max_tokens должен быть от 1 до 16384",
		)
	}

	if cfg.ContextBudgetTokens < 1024 ||
		cfg.ContextBudgetTokens > 128000 {

		return Config{}, fmt.Errorf(
			"context_budget_tokens должен быть от 1024 до 128000",
		)
	}

	if cfg.MaxTokens+256 >= cfg.ContextBudgetTokens {
		return Config{}, fmt.Errorf(
			"необходимо оставить место для входного контекста",
		)
	}

	switch cfg.TokenCountMode {
	case "api", "local":
	default:
		return Config{}, fmt.Errorf(
			"token_count_mode должен быть api или local",
		)
	}

	absolutePath, err := filepath.Abs(path)

	if err != nil {
		return Config{}, err
	}

	cfg.ConfigPath = absolutePath

	return cfg, nil
}
