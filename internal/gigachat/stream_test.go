package gigachat

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestReadStream(t *testing.T) {
	input := `data: {"choices":[{"delta":{"content":"Привет"}}]}

data: {"choices":[{"delta":{"content":", Максим!"}}]}

data: [DONE]
`

	var live strings.Builder

	answer, err := readStream(
		strings.NewReader(input),
		func(text string) {
			live.WriteString(text)
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := "Привет, Максим!"

	if answer != expected {
		t.Fatalf(
			"ожидалось %q, получено %q",
			expected,
			answer,
		)
	}

	if live.String() != expected {
		t.Fatal("callback получил неверный текст")
	}
}

func TestInterruptedStream(t *testing.T) {
	input := `data: {"choices":[{"delta":{"content":"Привет"}}]}

`

	answer, err := readStream(
		strings.NewReader(input),
		nil,
	)

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf(
			"ожидалась ошибка обрыва потока, получено %v",
			err,
		)
	}

	if answer != "Привет" {
		t.Fatalf(
			"частичный ответ потерян: %q",
			answer,
		)
	}
}

func TestReadStreamUsage(t *testing.T) {
	input := `data: {"choices":[{"index":0,"delta":{"content":"Привет!"}}]}

data: {"choices":[{"index":0,"delta":{"content":""},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":3,"precached_prompt_tokens":5,"total_tokens":13}}

data: [DONE]
`

	var meta StreamMeta

	answer, err := readStreamWithMeta(
		strings.NewReader(input),
		nil,
		&meta,
	)

	if err != nil {
		t.Fatal(err)
	}

	if answer != "Привет!" {
		t.Fatal("неверный ответ")
	}

	if meta.Usage == nil {
		t.Fatal("статистика не получена")
	}

	if meta.Usage.TotalTokens != 13 {
		t.Fatal("неверный расход токенов")
	}

	if meta.FinishReason != "stop" {
		t.Fatal("неверная причина завершения")
	}
}
