package validators

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/NdoleStudio/httpmock/pkg/models"
)

func TestIPv6HandlerValidatorRejectsFieldsBeforeTurnstile(t *testing.T) {
	v := NewIPv6HandlerValidator(func(context.Context, string) (bool, error) {
		t.Fatal("invalid fields reached Turnstile")
		return false, nil
	})
	timeout := 31
	_, issues, err := v.ValidateRequest(context.Background(), models.IPv6Request{
		URL: "https://[example.org]/", Method: "CONNECT", TimeoutSeconds: &timeout,
		Body: strings.Repeat("x", 65537), Headers: []models.HeaderPair{{Name: "Host", Value: "bad\nvalue"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"url", "method", "timeoutSeconds", "body", "headers[0].name", "headers[0].value"}
	if len(issues) != len(want) {
		t.Fatal(issues)
	}
	for i, field := range want {
		if issues[i].Field != field {
			t.Fatal(issues)
		}
	}
}

func TestIPv6HandlerValidatorTurnstile(t *testing.T) {
	ctx := context.Background()
	unavailable := errors.New("unavailable")
	for _, tc := range []struct {
		valid                bool
		providerErr, wantErr error
	}{
		{true, nil, nil}, {false, nil, ErrTurnstileRejected}, {false, unavailable, unavailable},
	} {
		v := NewIPv6HandlerValidator(func(got context.Context, token string) (bool, error) {
			if got != ctx || token != "test-token" {
				t.Fatal("incorrect verification input")
			}
			return tc.valid, tc.providerErr
		})
		r, issues, err := v.ValidateRequest(ctx, models.IPv6Request{URL: "example.org", Token: "test-token"})
		if !errors.Is(err, tc.wantErr) || len(issues) != 0 || r.Token != "" {
			t.Fatal(issues, err)
		}
		if err == nil && (r.URL != "https://example.org" || *r.TimeoutSeconds != 5 || r.Method != "GET") {
			t.Fatal(r)
		}
	}
}
