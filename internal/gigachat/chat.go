package gigachat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const chatURL = "https://api.giga.chat/v1/chat/completions"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Stream      bool      `json:"stream"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type Choice struct {
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

type ChatResponse struct {
	Choices []Choice `json:"choices"`
	Model   string   `json:"model"`
}

type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf(
		"GigaChat API: HTTP %d\nОтвет сервера: %q",
		e.StatusCode,
		e.Body,
	)
}

func sendMessage(
	client *http.Client,
	accessToken string,
	model string,
	temperature float64,
	messages []Message,
) (string, error) {

	requestData := ChatRequest{
		Model:       model,
		Messages:    messages,
		Stream:      false,
		Temperature: temperature,
	}

	jsonData, err := json.Marshal(requestData)

	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		chatURL,
		bytes.NewReader(jsonData),
	)

	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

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

	var chatResponse ChatResponse

	err = json.NewDecoder(resp.Body).Decode(&chatResponse)

	if err != nil {
		return "", err
	}

	if len(chatResponse.Choices) == 0 {
		return "", fmt.Errorf("сервер не вернул ответ")
	}

	return chatResponse.Choices[0].Message.Content, nil
}
