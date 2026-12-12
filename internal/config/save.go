package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func SaveAuthorizationKey(
	cfg Config,
	key string,
) error {

	key = strings.TrimSpace(key)

	if key == "" {
		return fmt.Errorf(
			"нельзя сохранить пустой ключ",
		)
	}

	if cfg.AuthMode != "plain" {
		return fmt.Errorf(
			"сохранение открытого ключа запрещено в этом режиме",
		)
	}

	if cfg.ConfigPath == "" {
		return fmt.Errorf(
			"путь к конфигурации не определён",
		)
	}

	data, err := os.ReadFile(cfg.ConfigPath)

	if os.IsNotExist(err) {
		data, err = json.Marshal(cfg)
	}

	if err != nil {
		return err
	}

	var settings map[string]json.RawMessage

	if err := json.Unmarshal(
		data,
		&settings,
	); err != nil {
		return err
	}

	if settings == nil {
		return fmt.Errorf(
			"конфигурация должна быть JSON-объектом",
		)
	}

	encodedKey, err := json.Marshal(key)

	if err != nil {
		return err
	}

	settings["authorization_key"] = encodedKey
	settings["auth_mode"] = json.RawMessage(`"plain"`)

	output, err := json.MarshalIndent(
		settings,
		"",
		"    ",
	)

	if err != nil {
		return err
	}

	return writeConfig(
		cfg.ConfigPath,
		append(output, '\n'),
	)
}

func writeConfig(path string, data []byte) error {
	directory := filepath.Dir(path)

	file, err := os.CreateTemp(
		directory,
		".giga-config-*",
	)

	if err != nil {
		return err
	}

	tempPath := file.Name()

	defer os.Remove(tempPath)
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(tempPath, path)
}
