package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestFirstRun(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"config.json",
	)

	cfg, err := Load(path)

	if err != nil {
		t.Fatal(err)
	}

	if cfg.AuthorizationKey != "" {
		t.Fatal("ключ должен быть пустым")
	}

	if cfg.AuthMode != "plain" {
		t.Fatal("неверный режим по умолчанию")
	}

	err = SaveAuthorizationKey(
		cfg,
		"fake-test-key",
	)

	if err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)

	if err != nil {
		t.Fatal(err)
	}

	if loaded.AuthorizationKey != "fake-test-key" {
		t.Fatal("ключ не был сохранён")
	}
}

func TestPreserveSettings(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"config.json",
	)

	original := []byte(`{
        "auth_mode": "plain",
        "authorization_key": "old-key",
        "temperature": 0.3,
        "custom_setting": true
    }`)

	if err := os.WriteFile(
		path, original, 0600,
	); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)

	if err != nil {
		t.Fatal(err)
	}

	if err := SaveAuthorizationKey(
		cfg, "new-key",
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	var settings map[string]json.RawMessage

	if err := json.Unmarshal(
		data, &settings,
	); err != nil {
		t.Fatal(err)
	}

	if string(settings["custom_setting"]) != "true" {
		t.Fatal("пользовательская настройка потеряна")
	}

	if string(settings["authorization_key"]) != `"new-key"` {
		t.Fatal("ключ не обновился")
	}

	if string(settings["temperature"]) != "0.3" {
		t.Fatal("температура изменилась")
	}
}
