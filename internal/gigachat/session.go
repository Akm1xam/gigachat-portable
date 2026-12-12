package gigachat

import (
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

	if err := session.authorize(); err != nil {
		return nil, err
	}

	return session, nil
}

func (s *Session) authorize() error {
	if s.token.AccessToken != "" &&
		time.Now().Before(s.refreshAt) {
		return nil
	}

	started := time.Now()

	token, err := getAccessToken(
		s.client,
		s.authKey,
		s.scope,
	)

	if err != nil {
		return fmt.Errorf("ошибка авторизации: %w", err)
	}

	s.token = token
	s.refreshAt = started.Add(25 * time.Minute)

	return nil
}

func (s *Session) Ask(
	model string,
	temperature float64,
	messages []Message,
) (string, error) {

	if err := s.authorize(); err != nil {
		return "", err
	}

	answer, err := sendMessage(
		s.client,
		s.token.AccessToken,
		model,
		temperature,
		messages,
	)

	var apiErr *APIError

	if errors.As(err, &apiErr) &&
		apiErr.StatusCode == http.StatusUnauthorized {

		s.refreshAt = time.Time{}

		if err := s.authorize(); err != nil {
			return "", err
		}

		return sendMessage(
			s.client,
			s.token.AccessToken,
			model,
			temperature,
			messages,
		)
	}

	return answer, err
}
