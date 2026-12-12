package gigachat

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Session struct {
	client    *http.Client
	authKey   string
	scope     string
	token     TokenResponse
	refreshAt time.Time
}

func NewSession(
	authKey string,
	scope string,
	timeout time.Duration,
) (*Session, error) {

	client, err := newHTTPClient(timeout)

	if err != nil {
		return nil, err
	}

	session := &Session{
		client:  client,
		authKey: authKey,
		scope:   scope,
	}

	if err := session.authorize(
		context.Background(),
	); err != nil {
		return nil, err
	}

	return session, nil
}

func (s *Session) authorize(
	ctx context.Context,
) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	if s.token.AccessToken != "" &&
		time.Now().Before(s.refreshAt) {
		return nil
	}

	started := time.Now()

	token, err := getAccessToken(
		ctx,
		s.client,
		s.authKey,
		s.scope,
	)

	if err != nil {
		return fmt.Errorf(
			"ошибка авторизации: %w",
			err,
		)
	}

	s.token = token
	s.refreshAt = started.Add(25 * time.Minute)

	return nil
}

func (s *Session) AskStream(
	ctx context.Context,
	model string,
	temperature float64,
	messages []Message,
	onChunk func(string),
) (string, error) {

	if err := s.authorize(ctx); err != nil {
		return "", err
	}

	answer, err := streamMessage(
		ctx,
		s.client,
		s.token.AccessToken,
		model,
		temperature,
		messages,
		onChunk,
	)

	var apiErr *APIError

	if errors.As(err, &apiErr) &&
		apiErr.StatusCode == http.StatusUnauthorized &&
		ctx.Err() == nil {

		s.refreshAt = time.Time{}

		if err := s.authorize(ctx); err != nil {
			return "", err
		}

		return streamMessage(
			ctx,
			s.client,
			s.token.AccessToken,
			model,
			temperature,
			messages,
			onChunk,
		)
	}

	return answer, err
}
