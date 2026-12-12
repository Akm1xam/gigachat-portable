package gigachat

import "fmt"

const (
	contextOverhead = 128
	messageOverhead = 8
)

func LocalTokenCounts(
	messages []Message,
) []int {

	counts := make([]int, len(messages))

	for i, message := range messages {
		counts[i] = len(message.Content)
	}

	return counts
}

func ContextTokens(counts []int) int {
	total := contextOverhead

	for _, count := range counts {
		total += count + messageOverhead
	}

	return total
}

func FitContext(
	messages []Message,
	counts []int,
	budget int,
) ([]Message, int, int, error) {

	if len(messages) == 0 ||
		len(messages) != len(counts) ||
		budget <= 0 {

		return nil, 0, 0, fmt.Errorf(
			"некорректные параметры контекста",
		)
	}

	for _, count := range counts {
		if count < 0 {
			return nil, 0, 0, fmt.Errorf(
				"некорректное количество токенов",
			)
		}
	}

	start := 0

	if messages[0].Role == "system" {
		start = 1
	}

	last := len(messages) - 1

	if last < start ||
		messages[last].Role != "user" ||
		(last-start)%2 != 0 {

		return nil, 0, 0, fmt.Errorf(
			"некорректная структура диалога",
		)
	}

	for i := start; i < last; i += 2 {
		if messages[i].Role != "user" ||
			messages[i+1].Role != "assistant" {

			return nil, 0, 0, fmt.Errorf(
				"нарушена последовательность сообщений",
			)
		}
	}

	total := ContextTokens(counts)
	removed := 0

	for total > budget && start < last {
		total -= counts[start] + messageOverhead
		total -= counts[start+1] + messageOverhead

		start += 2
		removed++
	}

	if total > budget {
		return nil, removed, total, fmt.Errorf(
			"системный промпт и новый вопрос превышают бюджет контекста",
		)
	}

	result := make([]Message, 0, len(messages))

	if messages[0].Role == "system" {
		result = append(result, messages[0])
	}

	result = append(
		result,
		messages[start:]...,
	)

	return result, removed, total, nil
}
