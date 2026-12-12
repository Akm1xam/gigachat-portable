package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"gigachat-portable/internal/config"
	"gigachat-portable/internal/gigachat"
	"gigachat-portable/internal/terminal"
)

const version = "0.4.0"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "[ERROR]", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String(
		"config",
		"",
		"путь к файлу конфигурации",
	)

	flag.Parse()

	fmt.Println("==============================")
	fmt.Println("       GIGA PORTABLE")
	fmt.Println("       Version " + version)
	fmt.Println("==============================")
	fmt.Println()

	cfg, err := config.Load(*configPath)

	if err != nil {
		return err
	}

	fmt.Println("[OK] Конфигурация загружена")
	fmt.Println("[...] Подключение к GigaChat")

	session, err := gigachat.NewSession(
		cfg.AuthorizationKey,
		cfg.Scope,
		time.Duration(cfg.RequestTimeoutSeconds)*time.Second,
	)

	if err != nil {
		return err
	}

	fmt.Println("[OK] Подключение установлено")
	fmt.Println("Модель:", cfg.Model)
	fmt.Println()
	fmt.Println("/help — команды")
	fmt.Println("/new  — новый диалог")
	fmt.Println("/exit — выход")
	fmt.Println()

	history := make([]gigachat.Message, 0)

	scanner := bufio.NewScanner(os.Stdin)

	scanner.Buffer(
		make([]byte, 4096),
		1024*1024,
	)

	for {
		fmt.Print("Вы > ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			continue
		}

		switch strings.ToLower(input) {
		case "/exit", "/quit":
			fmt.Println("До встречи!")
			return nil

		case "/new":
			history = make([]gigachat.Message, 0)
			fmt.Println("[OK] Начат новый диалог")
			continue

		case "/help":
			printHelp()
			continue

		case "/status":
			fmt.Println("Модель:", cfg.Model)
			fmt.Println("Температура:", cfg.Temperature)
			fmt.Println("Сообщений в памяти:", len(history))
			fmt.Println("Тема:", cfg.Theme)
			continue
		}

		if strings.HasPrefix(input, "/") {
			fmt.Println("Неизвестная команда. Введи /help.")
			continue
		}

		userMessage := gigachat.Message{
			Role:    "user",
			Content: input,
		}

		messages := make(
			[]gigachat.Message,
			0,
			len(history)+2,
		)

		if cfg.SystemPrompt != "" {
			messages = append(messages, gigachat.Message{
				Role:    "system",
				Content: cfg.SystemPrompt,
			})
		}

		messages = append(messages, history...)
		messages = append(messages, userMessage)

		fmt.Println()

		if cfg.OutputMode == "live" {
			fmt.Println("GigaChat >")
			fmt.Println()
		} else {
			fmt.Print("Генерация ответа")
		}

		started := time.Now()

		ctx, stop := signal.NotifyContext(
			context.Background(),
			os.Interrupt,
		)

		chunks := 0

		onChunk := func(text string) {
			chunks++

			if cfg.OutputMode == "live" {
				terminal.PrintChunk(text)
			} else if chunks == 1 || chunks%20 == 0 {
				fmt.Print(".")
			}
		}

		answer, err := session.AskStream(
			ctx,
			cfg.Model,
			cfg.Temperature,
			messages,
			onChunk,
		)

		cancelled := ctx.Err() == context.Canceled

		stop()

		fmt.Println()

		if err != nil {
			if cfg.OutputMode == "markdown" &&
				answer != "" {
				terminal.PrintAnswer(answer, cfg.Theme)
			}

			if cancelled {
				fmt.Println("[!] Генерация отменена")
			} else {
				fmt.Fprintln(os.Stderr, "[ERROR]", err)
			}

			fmt.Println(
				"Незавершённый ответ не добавлен в историю.",
			)

			fmt.Println()
			continue
		}

		elapsed := time.Since(started)

		history = append(
			history,
			userMessage,
			gigachat.Message{
				Role:    "assistant",
				Content: answer,
			},
		)

		maxMessages := cfg.MaxHistoryTurns * 2

		if len(history) > maxMessages {
			history = history[len(history)-maxMessages:]
		}

		if cfg.OutputMode == "markdown" {
			fmt.Println()
			fmt.Println("GigaChat >")
			fmt.Println()

			terminal.PrintAnswer(answer, cfg.Theme)
		}

		fmt.Printf(
			"\nВремя ответа: %.2f сек.\n\n",
			elapsed.Seconds(),
		)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("ошибка ввода: %w", err)
	}

	return nil
}

func printHelp() {
	fmt.Println()
	fmt.Println("Доступные команды:")
	fmt.Println("  /help   — показать справку")
	fmt.Println("  /new    — очистить память диалога")
	fmt.Println("  /status — состояние текущей сессии")
	fmt.Println("  /exit   — завершить работу")
	fmt.Println("  /quit   — завершить работу")
	fmt.Println()
}
