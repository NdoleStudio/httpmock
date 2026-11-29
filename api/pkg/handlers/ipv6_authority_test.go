package handlers

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NdoleStudio/httpmock/pkg/validators"
	"github.com/gofiber/fiber/v2"
)

func TestIPv6AuthorityAndHeaderBounds(t *testing.T) {
	app := fiber.New()
	RegisterIPv6Route(app, "api.test", validators.NewIPv6HandlerValidator(func(context.Context, string) (bool, error) { return false, nil }), nil)
	for _, tc := range []struct {
		host, forwarded, method string
		status                  int
	}{
		{"mock.test", "api.test", "OPTIONS", 404},
		{"api.test:443", "mock.test", "OPTIONS", 204},
		{"mock.test", "api.test", "POST", 404},
		{"api.test", "mock.test", "POST", 422},
	} {
		body := `{"url":"example.org","headers":[` + strings.Repeat(`{},`, 999) + `{}]}`
		req := httptest.NewRequest(tc.method, "https://"+tc.host+"/ipv6", strings.NewReader(body))
		req.Header.Set("X-Forwarded-Host", tc.forwarded)
		req.Header.Set("Content-Type", "application/json")
		res, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		out, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != tc.status || len(out) > 512 {
			t.Errorf("%+v: status %d, bytes %d", tc, res.StatusCode, len(out))
		}
	}
}
