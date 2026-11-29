package validators

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type TurnstileVerifier struct {
	secret, endpoint string
	client           *http.Client
}

func NewTurnstileVerifier(secret string) *TurnstileVerifier {
	return &TurnstileVerifier{secret: secret, endpoint: "https://challenges.cloudflare.com/turnstile/v0/siteverify", client: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (v *TurnstileVerifier) Verify(ctx context.Context, token string) (bool, error) {
	if token == "" || len(token) > 2048 {
		return false, nil
	}
	data := url.Values{"secret": {v.secret}, "response": {token}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := v.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return false, errors.New("verification service unavailable")
	}
	var reply struct {
		Success          bool
		Hostname, Action string
		Codes            []string `json:"error-codes"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&reply); err != nil {
		return false, err
	}
	for _, code := range reply.Codes {
		switch code {
		case "internal-error", "invalid-input-secret", "missing-input-secret":
			return false, errors.New("verification service unavailable")
		}
	}
	return reply.Success && reply.Hostname == "ipv6.httpmock.dev" && reply.Action == "ipv6_request", nil
}
