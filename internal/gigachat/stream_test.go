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
