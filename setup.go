package main

import (
	"fmt"
	"time"

	"gigachat-portable/internal/config"
	"gigachat-portable/internal/gigachat"
	"gigachat-portable/internal/security"
	"gigachat-portable/internal/terminal"
)

const studioURL = "https://developers.sber.ru/studio/workspaces/my-space/get/gigachat-api"

const documentationURL = "https://developers.sber.ru/docs/ru/gigachat/individuals-quickstart"

func printSetupGuide(colored bool) {
	fmt.Println()

	fmt.Println(
		terminal.Paint(
			"▌ НАСТРОЙКА GIGA PORTABLE",
			terminal.Green+terminal.Bold,
			colored,
		),
	)

	fmt.Println()
	fmt.Println("Для работы с GigaChat необходим Authorization Key.")
	fmt.Println("Получить его можно в личном кабинете Сбера.")
	fmt.Println()

	fmt.Println(
		terminal.Paint(
			"│ Как получить ключ?",
			terminal.Cyan+terminal.Bold,
			colored,
		),
	)

	fmt.Println()
	fmt.Println("1. Откройте личный кабинет Studio:")

	fmt.Println(
		terminal.Paint(
			"   "+studioURL,
			terminal.Cyan,
			colored,
		),
	)

	fmt.Println()
	fmt.Println("2. Войдите с помощью Сбер ID.")
	fmt.Println("3. Создайте проект GigaChat API.")
	fmt.Println("4. Перейдите в раздел «Настройки API».")
	fmt.Println("5. Нажмите кнопку «Получить ключ».")
	fmt.Println("6. Скопируйте значение Authorization Key.")
	fmt.Println()

	fmt.Println("Подробная официальная инструкция:")

	fmt.Println(
		terminal.Paint(
			documentationURL,
			terminal.Cyan,
			colored,
		),
	)

	fmt.Println()
	fmt.Println("Не путайте Authorization Key с Client ID,")
	fmt.Println("Client Secret или временным Access Token.")
	fmt.Println()
	fmt.Println("Вставьте ключ без префикса Basic.")
	fmt.Println("Вводимые символы не отображаются.")
	fmt.Println()

	fmt.Println(
		"После успешной проверки ключ будет сохранён",
	)

	fmt.Println(
		"в config.json в открытом виде.",
	)

	fmt.Println(
		"Не передавайте этот файл другим людям.",
	)

	fmt.Println()
}

func connect(
	cfg *config.Config,
	forceSetup bool,
	colored bool,
) (*gigachat.Session, error) {

	if forceSetup && cfg.AuthMode != "plain" {
		return nil, fmt.Errorf(
			"-setup-key доступен только в режиме plain",
		)
	}

	needsSetup := cfg.AuthMode == "plain" &&
		(cfg.AuthorizationKey == "" || forceSetup)

	var authKey string
	var err error

	if needsSetup {
		printSetupGuide(colored)

		authKey, err = security.Resolve(
			"prompt",
			"",
			"",
		)
	} else {
		authKey, err = security.Resolve(
			cfg.AuthMode,
			cfg.AuthorizationKey,
			cfg.CredentialsPath,
		)
	}

	if err != nil {
		return nil, err
	}

	fmt.Println()
	fmt.Println("[...] Проверка авторизации...")

	session, err := gigachat.NewSession(
		authKey,
		cfg.Scope,
		time.Duration(
			cfg.RequestTimeoutSeconds,
		)*time.Second,
	)

	if err != nil {
		if cfg.AuthMode == "plain" {
			fmt.Println()
			fmt.Println("Не удалось подключиться.")
			fmt.Println("Проверьте интернет, ключ и Scope.")

			if !needsSetup {
				fmt.Println(
					"Для замены ключа запустите программу с -setup-key.",
				)
			}
		}

		return nil, err
	}

	if needsSetup {
		if err := config.SaveAuthorizationKey(
			*cfg,
			authKey,
		); err != nil {
			return nil, fmt.Errorf(
				"ключ принят API, но конфигурация не сохранена: %w",
				err,
			)
		}

		cfg.AuthorizationKey = authKey

		fmt.Println(
			terminal.Paint(
				"[OK] Authorization Key сохранён",
				terminal.Green,
				colored,
			),
		)

		fmt.Println("При следующем запуске ввод не потребуется.")
	}

	return session, nil
}
