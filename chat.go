package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
	"io"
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
}

type Choice struct {
    Message      Message `json:"message"`
    FinishReason string  `json:"finish_reason"`
}

type ChatResponse struct {
    Choices []Choice `json:"choices"`
    Model   string   `json:"model"`
}

func sendMessage(
	client *http.Client,
	accessToken string,
	question string,
) (string, error) {

	requestData := ChatRequest{
		Model: "GigaChat-3-Ultra",
		Messages: []Message{
			{
				Role:    "user",
				Content: question,
			},
		},
		Stream:      false,
		Temperature: 0.5,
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
    body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))

    if err != nil {
        return "", fmt.Errorf(
            "HTTP %d: не удалось прочитать ошибку: %w",
            resp.StatusCode,
            err,
        )
    }

    return "", fmt.Errorf(
        "ошибка GigaChat API: HTTP %d\nОтвет сервера: %q",
        resp.StatusCode,
        string(body),
    )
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