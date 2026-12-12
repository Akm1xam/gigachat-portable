package gigachat

import "testing"

func TestFitContext(t *testing.T) {
	messages := []Message{
		{Role: "system", Content: "Instructions"},
		{Role: "user", Content: "Old question"},
		{Role: "assistant", Content: "Old answer"},
		{Role: "user", Content: "New question"},
	}

	counts := []int{20, 100, 200, 30}

	result, removed, total, err :=
		FitContext(messages, counts, 250)

	if err != nil {
		t.Fatal(err)
	}

	if removed != 1 {
		t.Fatalf(
			"ожидалось удаление одной пары, получено %d",
			removed,
		)
	}

	if len(result) != 2 {
		t.Fatal("неверное количество сообщений")
	}

	if result[0].Role != "system" {
		t.Fatal("системный промпт потерян")
	}

	if result[1].Content != "New question" {
		t.Fatal("новый вопрос потерян")
	}

	if total != 194 {
		t.Fatalf("неверная оценка: %d", total)
	}

	if len(messages) != 4 ||
		messages[1].Content != "Old question" {

		t.Fatal("исходная история была изменена")
	}
}

func TestContextTooLarge(t *testing.T) {
	messages := []Message{
		{Role: "system", Content: "Instructions"},
		{Role: "user", Content: "Long question"},
	}

	counts := []int{100, 10000}

	_, _, _, err := FitContext(
		messages,
		counts,
		1000,
	)

	if err == nil {
		t.Fatal(
			"слишком большой запрос не был отклонён",
		)
	}
}

func TestContextWithoutSystem(t *testing.T) {
	messages := []Message{
		{Role: "user", Content: "Question"},
	}

	result, removed, _, err := FitContext(
		messages,
		[]int{50},
		1000,
	)

	if err != nil {
		t.Fatal(err)
	}

	if removed != 0 || len(result) != 1 {
		t.Fatal("неверная обработка первого вопроса")
	}
}
