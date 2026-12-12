package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"gigachat-portable/internal/config"
	"gigachat-portable/internal/gigachat"
	"gigachat-portable/internal/security"
	"gigachat-portable/internal/terminal"

	"golang.org/x/term"
)

const version = "0.8.0"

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
		"путь к конфигурации",
	)

	initKey := flag.Bool(
		"init-key",
		false,
		"создать зашифрованное хранилище ключа",
	)

	flag.Parse()

	cfg, err := config.Load(*configPath)

	if err != nil {
		return err
	}

	ansi, restore := terminal.EnableConsole()

	defer restore()

	colored := terminal.ColorEnabled(
		ansi, cfg.Theme,
	)

	terminal.PrintBanner(version, colored)

	fmt.Println("[OK] Конфигурация загружена")

	if *initKey {
		if cfg.AuthMode != "encrypted" {
			return fmt.Errorf(
				"для создания хранилища установите auth_mode: encrypted",
			)
		}

		if err := security.Initialize(
			cfg.CredentialsPath,
		); err != nil {
			return err
		}

		fmt.Println("[OK] Хранилище создано")
		fmt.Println("Теперь можно запустить приложение")

		return nil
	}

	fmt.Println("Режим авторизации:", cfg.AuthMode)

	if cfg.AuthMode == "plain" {
		fmt.Println(
			"[!] Ключ хранится в открытом виде",
		)
	}

	authKey, err := security.Resolve(
		cfg.AuthMode,
		cfg.AuthorizationKey,
		cfg.CredentialsPath,
	)

	if err != nil {
		return err
	}

	if cfg.AuthMode == "encrypted" {
		fmt.Println("[OK] Хранилище разблокировано")
	}

	fmt.Println("[...] Подключение к GigaChat")

	session, err := gigachat.NewSession(
		authKey,
		cfg.Scope,
		time.Duration(
			cfg.RequestTimeoutSeconds,
		)*time.Second,
	)

	if err != nil {
		return err
	}

	state := &chatState{
		cfg:     cfg,
		session: session,
		input:   terminal.NewInput(ansi),
		ansi:    ansi,
	}

	fmt.Println(
		terminal.Paint(
			"[OK] Подключение установлено",
			terminal.Green,
			colored,
		),
	)

	fmt.Printf("Модель: %q\n", cfg.Model)
	fmt.Println("Введи /help для списка команд.")
	fmt.Println()

	for {
		prompt := terminal.Paint(
			"Вы > ",
			terminal.Cyan,
			colored,
		)

		line, err := state.input.ReadLine(prompt)

		if errors.Is(err, io.EOF) {
			fmt.Println()
			return nil
		}

		if err != nil &&
			!errors.Is(err, term.ErrPasteIndicator) {
			return err
		}

		question, exit, err :=
			state.handleInput(line)

		if errors.Is(err, io.EOF) {
			fmt.Println()
			return nil
		}

		if err != nil {
			fmt.Fprintln(os.Stderr, "[ERROR]", err)
			continue
		}

		if exit {
			fmt.Println("До встречи!")
			return nil
		}

		if strings.TrimSpace(question) == "" {
			continue
		}

		state.generate(question)
	}
}

func (s *chatState) generate(question string) {
	userMessage := gigachat.Message{
		Role:    "user",
		Content: question,
	}

	messages := make(
		[]gigachat.Message,
		0,
		len(s.history)+2,
	)

	if s.cfg.SystemPrompt != "" {
		messages = append(
			messages,
			gigachat.Message{
				Role:    "system",
				Content: s.cfg.SystemPrompt,
			},
		)
	}

	messages = append(messages, s.history...)
	messages = append(messages, userMessage)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)

	defer stop()

	if s.cfg.TokenCountMode == "api" {
		fmt.Println("Оценка контекста...")
	}

	messages, removed, estimated, err :=
		s.fitMessages(
			ctx,
			messages,
			s.cfg.MaxTokens,
		)

	if err != nil {
		fmt.Fprintln(os.Stderr, "[ERROR]", err)

		fmt.Println(
			"Попробуйте сократить вопрос или изменить бюджет контекста.",
		)

		return
	}

	if removed > 0 {
		fmt.Printf(
			"[!] Из запроса исключено старых пар: %d\n",
			removed,
		)
	}

	if s.cfg.ShowTokenUsage {
		fmt.Printf(
			"Входной контекст: ~%d токенов\n",
			estimated,
		)
	}

	started := time.Now()

	colored := terminal.ColorEnabled(
		s.ansi, s.cfg.Theme,
	)

	theme := s.cfg.Theme

	if !colored {
		theme = "ascii"
	}

	live := s.cfg.OutputMode == "live"

	fmt.Println()

	stopSpinner := func() {}

	if live {
		fmt.Println(
			terminal.Paint(
				"GigaChat >",
				terminal.Green,
				colored,
			),
		)
		fmt.Println()
	} else {
		stopSpinner = terminal.StartSpinner(s.ansi)
	}

	onChunk := func(text string) {
		if live {
			terminal.PrintChunk(text)
		}
	}

	answer, meta, err := s.session.AskStream(
		ctx,
		s.cfg.Model,
		s.cfg.Temperature,
		s.cfg.MaxTokens,
		messages,
		onChunk,
	)

	stopSpinner()

	s.recordUsage(meta, err)

	cancelled := errors.Is(
		ctx.Err(),
		context.Canceled,
	)

	if err != nil {
		fmt.Println()

		if !live && answer != "" {
			terminal.PrintAnswer(answer, theme)
		}

		if cancelled {
			fmt.Println("[!] Генерация отменена")
		} else {
			fmt.Fprintln(os.Stderr, "[ERROR]", err)
		}

		fmt.Println()
		return
	}

	s.history = append(
		s.history,
		userMessage,
		gigachat.Message{
			Role:    "assistant",
			Content: answer,
		},
	)

	maxMessages := s.cfg.MaxHistoryTurns * 2

	if len(s.history) > maxMessages {
		s.history = s.history[len(s.history)-maxMessages:]
	}

	if !live {
		fmt.Println(
			terminal.Paint(
				"GigaChat >",
				terminal.Green,
				colored,
			),
		)

		terminal.PrintAnswer(answer, theme)
	}

	if meta.FinishReason == "length" {
		fmt.Println()
		fmt.Println(
			"[!] Ответ ограничен параметром max_tokens.",
		)
	}

	s.printLastUsage(meta)

	if s.cfg.ShowResponseTimeEnabled() {
		fmt.Printf(
			"\nВремя ответа: %.2f сек.\n\n",
			time.Since(started).Seconds(),
		)
	}
}
