package gigachat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const tokensURL = "https://api.giga.chat/v1/tokens/count"

type TokenCountRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type TokenCountResult struct {
	Tokens *int `json:"tokens"`
	Index  *int `json:"index"`
}

func (s *Session) fetchTokenCounts(
	ctx context.Context,
	model string,
	texts []string,
) ([]int, error) {

	requestData := TokenCountRequest{
		Model: model,
		Input: texts,
	}

	data, err := json.Marshal(requestData)

	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		tokensURL,
		bytes.NewReader(data),
	)

	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set(
		"Authorization",
		"Bearer "+s.token.AccessToken,
	)

	resp, err := s.client.Do(req)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(
			io.LimitReader(resp.Body, 4096),
		)

		if err != nil {
			return nil, err
		}

		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Body:       string(body),
		}
	}

	var results []TokenCountResult

	err = json.NewDecoder(
		io.LimitReader(resp.Body, 1024*1024),
	).Decode(&results)

	if err != nil {
		return nil, err
	}

	if len(results) != len(texts) {
		return nil, fmt.Errorf(
			"неверное количество результатов токенизации",
		)
	}

	counts := make([]int, len(texts))
	seen := make([]bool, len(texts))

	for i, result := range results {
		index := i

		if result.Index != nil {
			index = *result.Index
		}

		if index < 0 ||
			index >= len(counts) ||
			seen[index] ||
			result.Tokens == nil ||
			*result.Tokens < 0 {

			return nil, fmt.Errorf(
				"некорректный результат токенизации",
			)
		}

		counts[index] = *result.Tokens
		seen[index] = true
	}

	return counts, nil
}

func (s *Session) CountTokens(
	ctx context.Context,
	model string,
	texts []string,
) ([]int, error) {

	if len(texts) == 0 {
		return nil, nil
	}

	if err := s.authorize(ctx); err != nil {
		return nil, err
	}

	counts, err := s.fetchTokenCounts(
		ctx, model, texts,
	)

	var apiErr *APIError

	if errors.As(err, &apiErr) &&
		apiErr.StatusCode == http.StatusUnauthorized &&
		ctx.Err() == nil {

		s.refreshAt = time.Time{}

		if err := s.authorize(ctx); err != nil {
			return nil, err
		}

		return s.fetchTokenCounts(
			ctx, model, texts,
		)
	}

	return counts, err
}
