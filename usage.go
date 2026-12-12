package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"gigachat-portable/internal/gigachat"
	"gigachat-portable/internal/terminal"
)

type SessionUsage struct {
	Requests     int
	Failed       int
	WithUsage    int
	WithoutUsage int

	PromptTokens     int64
	CompletionTokens int64
	CachedTokens     int64
	TotalTokens      int64
}

func (s *chatState) recordUsage(
	meta gigachat.StreamMeta,
	err error,
) {

	s.usage.Requests++

	if err != nil {
		s.usage.Failed++
	}

	if meta.Usage == nil {
		s.usage.WithoutUsage++
		return
	}

	s.usage.WithUsage++

	u := meta.Usage

	s.usage.PromptTokens += u.PromptTokens
	s.usage.CompletionTokens += u.CompletionTokens
	s.usage.CachedTokens += u.PrecachedPromptTokens
	s.usage.TotalTokens += u.TotalTokens
}

func (s *chatState) printUsage() {
	u := s.usage

	fmt.Println()
	fmt.Println("СТАТИСТИКА СЕССИИ")
	fmt.Println("==============================")

	fmt.Printf("Запросов:           %d\n", u.Requests)
	fmt.Printf("С ошибками:         %d\n", u.Failed)
	fmt.Printf("Со статистикой:     %d\n", u.WithUsage)
	fmt.Printf("Без статистики:     %d\n", u.WithoutUsage)

	fmt.Println("------------------------------")

	fmt.Printf("Входных токенов:    %d\n", u.PromptTokens)
	fmt.Printf("Выходных токенов:   %d\n", u.CompletionTokens)
	fmt.Printf("Кэшированных:       %d\n", u.CachedTokens)
	fmt.Printf("Всего по API:       %d\n", u.TotalTokens)

	if u.WithoutUsage > 0 {
		fmt.Println()
		fmt.Println("[!] Статистика может быть неполной.")
	}

	fmt.Println()
}

func (s *chatState) printLastUsage(
	meta gigachat.StreamMeta,
) {

	if !s.cfg.ShowTokenUsage {
		return
	}

	if meta.Usage == nil {
		fmt.Println("Статистика токенов недоступна.")
		return
	}

	u := meta.Usage

	fmt.Printf(
		"\nТокены: вход %d | выход %d | кэш %d | всего %d\n",
		u.PromptTokens,
		u.CompletionTokens,
		u.PrecachedPromptTokens,
		u.TotalTokens,
	)
}

func (s *chatState) countMessages(
	ctx context.Context,
	messages []gigachat.Message,
) ([]int, error) {

	if s.cfg.TokenCountMode == "local" {
		return gigachat.LocalTokenCounts(
			messages,
		), nil
	}

	texts := make([]string, len(messages))

	for i, message := range messages {
		texts[i] = message.Content
	}

	return s.session.CountTokens(
		ctx,
		s.cfg.Model,
		texts,
	)
}

func (s *chatState) fitMessages(
	ctx context.Context,
	messages []gigachat.Message,
	maxTokens int,
) ([]gigachat.Message, int, int, error) {

	counts, err := s.countMessages(
		ctx, messages,
	)

	if err != nil {
		return nil, 0, 0, fmt.Errorf(
			"не удалось оценить контекст: %w",
			err,
		)
	}

	inputBudget :=
		s.cfg.ContextBudgetTokens - maxTokens

	return gigachat.FitContext(
		messages,
		counts,
		inputBudget,
	)
}

func (s *chatState) printContext() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)

	defer stop()

	var messages []gigachat.Message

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

	counts, err := s.countMessages(
		ctx, messages,
	)

	if err != nil {
		return err
	}

	used := gigachat.ContextTokens(counts)

	inputBudget :=
		s.cfg.ContextBudgetTokens - s.cfg.MaxTokens

	percent := float64(used) /
		float64(inputBudget) * 100

	fmt.Println()
	fmt.Println("КОНТЕКСТНОЕ ОКНО")
	fmt.Println("==============================")

	fmt.Printf("Модель: %q\n", s.cfg.Model)
	fmt.Println("Метод подсчёта:", s.cfg.TokenCountMode)
	fmt.Println("Сообщений:", len(s.history))
	fmt.Println("Общий бюджет:", s.cfg.ContextBudgetTokens)
	fmt.Println("Резерв на ответ:", s.cfg.MaxTokens)

	fmt.Printf(
		"Входной контекст: ~%d / %d токенов\n",
		used,
		inputBudget,
	)

	fmt.Printf(
		"Заполнение: %.1f%%\n",
		percent,
	)

	if used > inputBudget {
		fmt.Println(
			"[!] При следующем запросе контекст будет сокращён.",
		)
	}

	fmt.Println()

	return nil
}

func (s *chatState) compact() error {
	if len(s.history) == 0 {
		fmt.Println("История пока пустая.")
		return nil
	}

	approved, err := s.confirm(
		"Создать краткое резюме диалога? Это расходует токены.",
	)

	if err != nil || !approved {
		return err
	}

	messages := make(
		[]gigachat.Message,
		0,
		len(s.history)+2,
	)

	messages = append(
		messages,
		gigachat.Message{
			Role: "system",
			Content: "Ты составляешь резюме разговора. " +
				"Сохраняй важные факты, требования, решения, " +
				"имена, технические детали и незавершённые задачи. " +
				"Не выдумывай информацию.",
		},
	)

	messages = append(messages, s.history...)

	messages = append(
		messages,
		gigachat.Message{
			Role: "user",
			Content: "Составь краткое структурированное " +
				"резюме предыдущего диалога для продолжения работы.",
		},
	)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)

	defer stop()

	maxTokens := min(s.cfg.MaxTokens, 1024)

	fmt.Println("Подготовка контекста...")

	fitted, removed, _, err := s.fitMessages(
		ctx,
		messages,
		maxTokens,
	)

	if err != nil {
		return err
	}

	if removed > 0 {
		return fmt.Errorf(
			"вся история не помещается в бюджет суммаризации",
		)
	}

	fmt.Println("Создание резюме...")

	summary, meta, err := s.session.AskStream(
		ctx,
		s.cfg.Model,
		0.2,
		maxTokens,
		fitted,
		nil,
	)

	s.recordUsage(meta, err)

	stop()

	if err != nil {
		return err
	}

	if meta.FinishReason != "stop" {
		return fmt.Errorf(
			"резюме не завершено штатно; история сохранена",
		)
	}

	fmt.Println()
	fmt.Println("Предлагаемое резюме:")

	theme := s.cfg.Theme

	if !terminal.ColorEnabled(s.ansi, theme) {
		theme = "ascii"
	}

	terminal.PrintAnswer(summary, theme)

	s.printLastUsage(meta)

	approved, err = s.confirm(
		"Заменить текущую историю этим резюме?",
	)

	if err != nil || !approved {
		return err
	}

	previousCount := len(s.history)

	s.history = []gigachat.Message{
		{
			Role: "user",
			Content: "Служебное резюме предыдущего диалога. " +
				"Используй его как справочный контекст.",
		},
		{
			Role:    "assistant",
			Content: summary,
		},
	}

	fmt.Printf(
		"[OK] История сокращена: %d → %d сообщений\n",
		previousCount,
		len(s.history),
	)

	return nil
}
