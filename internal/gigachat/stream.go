package gigachat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Usage struct {
	PromptTokens          int64 `json:"prompt_tokens"`
	CompletionTokens      int64 `json:"completion_tokens"`
	PrecachedPromptTokens int64 `json:"precached_prompt_tokens"`
	TotalTokens           int64 `json:"total_tokens"`
}

type StreamMeta struct {
	Usage        *Usage
	FinishReason string
}

type StreamChunk struct {
	Choices []struct {
		Index        int    `json:"index"`
		FinishReason string `json:"finish_reason"`
		Delta        struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`

	Error json.RawMessage `json:"error"`
	Usage *Usage          `json:"usage"`
}

func readStreamWithMeta(
	r io.Reader,
	onChunk func(string),
	meta *StreamMeta,
) (string, error) {

	scanner := bufio.NewScanner(r)

	scanner.Buffer(
		make([]byte, 4096),
		1024*1024,
	)

	var answer strings.Builder
	var data []string

	process := func() (bool, error) {
		if len(data) == 0 {
			return false, nil
		}

		payload := strings.Join(data, "\n")
		data = nil

		if strings.TrimSpace(payload) == "[DONE]" {
			return true, nil
		}

		var chunk StreamChunk

		if err := json.Unmarshal(
			[]byte(payload),
			&chunk,
		); err != nil {
			return false, fmt.Errorf(
				"ошибка SSE: %w", err,
			)
		}

		if len(chunk.Error) > 0 &&
			string(chunk.Error) != "null" {
			return false, fmt.Errorf(
				"сервер прислал событие ошибки",
			)
		}

		if chunk.Usage != nil {
			meta.Usage = chunk.Usage
		}

		for _, choice := range chunk.Choices {
			if choice.Index == 0 &&
				choice.FinishReason != "" {

				meta.FinishReason = choice.FinishReason
			}
		}

		for _, choice := range chunk.Choices {
			if choice.Index != 0 ||
				choice.Delta.Role == "function_in_progress" {
				continue
			}

			text := choice.Delta.Content

			if text == "" {
				continue
			}

			answer.WriteString(text)

			if onChunk != nil {
				onChunk(text)
			}
		}

		return false, nil
	}

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			done, err := process()

			if done || err != nil {
				return answer.String(), err
			}

			continue
		}

		if value, ok := strings.CutPrefix(
			line, "data:",
		); ok {
			data = append(
				data,
				strings.TrimPrefix(value, " "),
			)
		}
	}

	if err := scanner.Err(); err != nil {
		return answer.String(), err
	}

	done, err := process()

	if done || err != nil {
		return answer.String(), err
	}

	return answer.String(), io.ErrUnexpectedEOF
}

func streamMessage(
	ctx context.Context,
	client *http.Client,
	accessToken string,
	model string,
	temperature float64,
	maxTokens int,
	messages []Message,
	onChunk func(string),
	meta *StreamMeta,
) (string, error) {

	requestData := ChatRequest{
		Model:       model,
		Messages:    messages,
		Stream:      true,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	jsonData, err := json.Marshal(requestData)

	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		chatURL,
		bytes.NewReader(jsonData),
	)

	if err != nil {
		return "", err
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	req.Header.Set(
		"Accept",
		"text/event-stream",
	)

	req.Header.Set(
		"Authorization",
		"Bearer "+accessToken,
	)

	resp, err := client.Do(req)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(
			io.LimitReader(resp.Body, 4096),
		)

		if err != nil {
			return "", fmt.Errorf(
				"HTTP %d: %w",
				resp.StatusCode,
				err,
			)
		}

		return "", &APIError{
			StatusCode: resp.StatusCode,
			Body:       string(body),
		}
	}

	answer, err := readStreamWithMeta(
		resp.Body,
		onChunk,
		meta,
	)

	if err != nil {
		return answer, err
	}

	if strings.TrimSpace(answer) == "" {
		return "", fmt.Errorf(
			"сервер вернул пустой ответ",
		)
	}

	return answer, nil
}

func readStream(
	r io.Reader,
	onChunk func(string),
) (string, error) {

	return readStreamWithMeta(
		r,
		onChunk,
		&StreamMeta{},
	)
}
