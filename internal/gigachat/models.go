package gigachat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

const modelsURL = "https://api.giga.chat/v1/models"

type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	OwnedBy string `json:"owned_by"`
}

type ModelsResponse struct {
	Data []Model `json:"data"`
}

func (s *Session) fetchModels(
	ctx context.Context,
) ([]Model, error) {

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		modelsURL,
		nil,
	)

	if err != nil {
		return nil, err
	}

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

	var result ModelsResponse

	err = json.NewDecoder(resp.Body).Decode(
		&result,
	)

	if err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (s *Session) ListModels(
	ctx context.Context,
) ([]string, error) {

	if err := s.authorize(ctx); err != nil {
		return nil, err
	}

	models, err := s.fetchModels(ctx)

	var apiErr *APIError

	if errors.As(err, &apiErr) &&
		apiErr.StatusCode == http.StatusUnauthorized &&
		ctx.Err() == nil {

		s.refreshAt = time.Time{}

		if err := s.authorize(ctx); err != nil {
			return nil, err
		}

		models, err = s.fetchModels(ctx)
	}

	if err != nil {
		return nil, err
	}

	var ids []string

	for _, model := range models {
		if strings.HasPrefix(
			strings.ToLower(model.ID),
			"gigachat",
		) {
			ids = append(ids, model.ID)
		}
	}

	sort.Strings(ids)

	if len(ids) == 0 {
		return nil, fmt.Errorf(
			"доступные чат-модели не найдены",
		)
	}

	return ids, nil
}
