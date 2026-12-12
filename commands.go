package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"

	"gigachat-portable/internal/config"
	"gigachat-portable/internal/gigachat"
	"gigachat-portable/internal/terminal"
)

type chatState struct {
	cfg     config.Config
	session *gigachat.Session
	input   *terminal.Input
	history []gigachat.Message
	ansi    bool
	usage   SessionUsage
}

func (s *chatState) handleInput(
	input string,
) (string, bool, error) {

	input = strings.TrimSpace(input)

	if input == "" {
		return "", false, nil
	}

	if !strings.HasPrefix(input, "/") {
		return input, false, nil
	}

	fields := strings.Fields(input)

	command := strings.ToLower(fields[0])

	switch command {
	case "/save", "/load", "/chats",
		"/delete", "/export", "/file":

		argument := strings.TrimSpace(
			input[len(fields[0]):],
		)

		return s.handleStorage(command, argument)

	case "/history":
		s.printHistory()

	case "/usage":
		s.printUsage()

	case "/context":
		return "", false, s.printContext()

	case "/usage-reset":
		s.usage = SessionUsage{}

		fmt.Println(
			"[OK] Локальная статистика сброшена",
		)

	case "/compact":
		return "", false, s.compact()

	case "/budget":
		if len(fields) != 2 {
			fmt.Println(
				"Использование: /budget TOKENS",
			)

			return "", false, nil
		}

		value, err := strconv.Atoi(fields[1])

		if err != nil || value < 1024 ||
			value > 128000 {

			fmt.Println(
				"Бюджет должен быть от 1024 до 128000",
			)

			return "", false, nil
		}

		if s.cfg.MaxTokens+256 >= value {
			fmt.Println(
				"Бюджет слишком мал для резерва ответа",
			)

			return "", false, nil
		}

		s.cfg.ContextBudgetTokens = value

		fmt.Printf(
			"[OK] Бюджет контекста: %d\n",
			value,
		)

	case "/exit", "/quit":
		return "", true, nil

	case "/new":
		s.history = nil
		fmt.Println("[OK] Начат новый диалог")

	case "/clear":
		terminal.Clear(s.ansi)

		terminal.PrintBanner(
			version,
			terminal.ColorEnabled(
				s.ansi, s.cfg.Theme,
			),
		)

	case "/help":
		printHelp()

	case "/status", "/settings":
		s.printSettings()

	case "/about":
		fmt.Println("GIGA Portable v" + version)
		fmt.Println("Разработчик: Maksim")
		fmt.Println("Язык программирования: Go")
		fmt.Println("Платформы: Windows, macOS")

	case "/multi":
		text, err := s.input.ReadMultiline()

		return text, false, err

	case "/models":
		models, err := s.loadModels()

		if err != nil {
			return "", false, err
		}

		fmt.Println()
		fmt.Println("Доступные модели:")

		for index, model := range models {
			active := ""

			if model == s.cfg.Model {
				active = " [active]"
			}

			fmt.Printf(
				"  %d. %q%s\n",
				index+1,
				model,
				active,
			)
		}

	case "/model":
		if len(fields) != 2 {
			fmt.Println(
				"Использование: /model <название>",
			)
			fmt.Println(
				"Список моделей: /models",
			)

			return "", false, nil
		}

		requested := fields[1]

		models, err := s.loadModels()

		if err != nil {
			return "", false, err
		}

		for _, model := range models {
			if strings.EqualFold(model, requested) {
				if s.cfg.Model == model {
					fmt.Println("Модель уже выбрана")
					return "", false, nil
				}

				s.cfg.Model = model
				s.history = nil

				fmt.Printf(
					"[OK] Модель изменена: %q\n",
					model,
				)

				fmt.Println(
					"[OK] Начат новый диалог",
				)

				return "", false, nil
			}
		}

		fmt.Println("Модель не найдена. Введи /models.")

	case "/mode":
		if len(fields) != 2 {
			fmt.Println(
				"Использование: /mode live|markdown",
			)

			return "", false, nil
		}

		switch strings.ToLower(fields[1]) {
		case "live":
			s.cfg.OutputMode = "live"
			fmt.Println("[OK] Включён потоковый вывод")

		case "markdown":
			s.cfg.OutputMode = "markdown"
			fmt.Println("[OK] Включён форматированный вывод")

		default:
			fmt.Println(
				"Режим должен быть live или markdown",
			)
		}

	default:
		fmt.Println(
			"Неизвестная команда. Введи /help.",
		)
	}

	return "", false, nil
}

func (s *chatState) loadModels() ([]string, error) {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)

	defer stop()

	fmt.Println("Получение списка моделей...")

	return s.session.ListModels(ctx)
}

func (s *chatState) printHistory() {
	fmt.Println()

	if len(s.history) == 0 {
		fmt.Println("Текущий диалог пуст.")
		fmt.Println()
		return
	}

	for index, message := range s.history {
		role := "Вы"

		if message.Role == "assistant" {
			role = "GigaChat"
		}

		fmt.Printf("[%d] %s:\n", index+1, role)

		terminal.PrintAnswer(
			message.Content,
			s.cfg.Theme,
		)
	}
}

func (s *chatState) printSettings() {
	fmt.Println()
	fmt.Printf("Модель: %q\n", s.cfg.Model)
	fmt.Println("Температура:", s.cfg.Temperature)
	fmt.Println("Режим авторизации:", s.cfg.AuthMode)
	fmt.Println("Хранение истории:", s.cfg.HistoryMode)
	fmt.Println("Максимум токенов ответа:", s.cfg.MaxTokens)
	fmt.Println("Бюджет контекста:", s.cfg.ContextBudgetTokens)
	fmt.Println("Метод подсчёта:", s.cfg.TokenCountMode)
	fmt.Println("Тема:", s.cfg.Theme)
	fmt.Println("Режим вывода:", s.cfg.OutputMode)
	fmt.Println("Время ответа:", s.cfg.ShowResponseTimeEnabled())

	fmt.Println(
		"Сообщений в памяти:",
		len(s.history),
	)

	fmt.Println(
		"Максимум пар сообщений:",
		s.cfg.MaxHistoryTurns,
	)

	fmt.Println(
		"Тайм-аут:",
		s.cfg.RequestTimeoutSeconds,
		"сек.",
	)

	fmt.Println("Authorization Key: [HIDDEN]")
	fmt.Println()
}

func printHelp() {
	fmt.Println()
	fmt.Println("Управление GIGA Portable")
	fmt.Println("========================")
	fmt.Println("/help      — список команд")
	fmt.Println("/new       — новый диалог")
	fmt.Println("/clear     — очистить экран")
	fmt.Println("/models    — доступные модели")
	fmt.Println("/model ID  — выбрать модель")
	fmt.Println("/mode MODE — live или markdown")
	fmt.Println("/save NAME    — сохранить диалог")
	fmt.Println("/load NAME    — загрузить диалог")
	fmt.Println("/chats        — список диалогов")
	fmt.Println("/delete NAME  — удалить диалог")
	fmt.Println("/export NAME FORMAT — экспорт md или txt")
	fmt.Println("/file PATH    — анализ файла")
	fmt.Println("/history      — текущий диалог")
	fmt.Println("/usage        — расход токенов")
	fmt.Println("/context      — размер контекста")
	fmt.Println("/usage-reset  — сброс статистики")
	fmt.Println("/compact      — сжать историю диалога")
	fmt.Println("/budget N     — бюджет контекста")
	fmt.Println("/multi     — многострочный ввод")
	fmt.Println("/settings  — настройки")
	fmt.Println("/status    — состояние сессии")
	fmt.Println("/about     — о программе")
	fmt.Println("/exit      — выход")
	fmt.Println()
	fmt.Println("↑ / ↓      — история ввода")
	fmt.Println("Tab        — автодополнение")
	fmt.Println("Ctrl+C     — отмена генерации")
	fmt.Println()
}
