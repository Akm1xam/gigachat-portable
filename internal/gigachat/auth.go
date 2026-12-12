package gigachat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

const oauthURL = "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
}

func getAccessToken(
	ctx context.Context,
	client *http.Client,
	authKey string,
	scope string,
) (TokenResponse, error) {

	data := url.Values{}
	data.Set("scope", scope)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		oauthURL,
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return TokenResponse{}, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("RqUID", uuid.NewString())
	req.Header.Set("Authorization", "Basic "+authKey)

	resp, err := client.Do(req)
	if err != nil {
		return TokenResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return TokenResponse{}, fmt.Errorf("ошибка авторизации: HTTP %d",
			resp.StatusCode,
		)
	}

	var token TokenResponse

	err = json.NewDecoder(resp.Body).Decode(&token)

	if err != nil {
		return TokenResponse{}, err
	}

	if token.AccessToken == "" {
		return TokenResponse{}, fmt.Errorf("получен пустой токен")
	}
	return token, nil

}
